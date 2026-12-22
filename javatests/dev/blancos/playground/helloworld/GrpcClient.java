package dev.blancos.playground.helloworld;

import dev.blancos.playground.helloworld.core.proto.GreeterGrpc;
import dev.blancos.playground.helloworld.core.proto.Greeting;
import dev.blancos.playground.helloworld.core.proto.GreetingBatch;
import dev.blancos.playground.helloworld.core.proto.HelloBatch;
import dev.blancos.playground.helloworld.core.proto.HelloRequest;
import io.grpc.ManagedChannel;
import io.grpc.netty.NettyChannelBuilder;
import java.time.Instant;
import java.util.List;
import java.util.Objects;
import java.util.concurrent.TimeUnit;

/** Verifies unary and streaming calls against the Go test server. */
public final class GrpcClient {
  private GrpcClient() {}

  private static HelloRequest request(String name) {
    return HelloRequest.newBuilder().setName(name).build();
  }

  private static Greeting expected(HelloRequest request) {
    return Greetings.create(request.getName(), Instant.ofEpochSecond(1700000000L, 123456789));
  }

  private static void check(String rpc, Object expected, Object actual) {
    if (!Objects.equals(expected, actual)) {
      throw new AssertionError(rpc + " returned " + actual + ", expected " + expected);
    }
  }

  private static void checkStreams(
      GreeterGrpc.GreeterBlockingV2Stub client, List<HelloRequest> input)
      throws Exception {
    HelloBatch requests = HelloBatch.newBuilder().addAllRequests(input).build();
    GreetingBatch.Builder replies = GreetingBatch.newBuilder();
    for (HelloRequest request : input) {
      replies.addGreetings(expected(request));
    }

    var list = client.listGreetings(requests);
    for (Greeting greeting : replies.getGreetingsList()) {
      check("ListGreetings", greeting, list.read());
    }
    // A read after the final reply must indicate successful end of stream.
    check("ListGreetings end", null, list.read());

    var collect = client.collectGreetings();
    for (HelloRequest request : input) {
      if (!collect.write(request)) {
        throw new AssertionError("CollectGreetings closed before receiving all requests");
      }
    }
    collect.halfClose();
    check("CollectGreetings", replies.build(), collect.read());
    check("CollectGreetings end", null, collect.read());

    var exchange = client.exchangeGreetings();
    for (int i = 0; i < input.size(); i++) {
      if (!exchange.write(input.get(i))) {
        throw new AssertionError("ExchangeGreetings closed before receiving all requests");
      }
      // Require each reply while the request stream is still open.
      check("ExchangeGreetings", replies.getGreetings(i), exchange.read());
    }
    exchange.halfClose();
    check("ExchangeGreetings end", null, exchange.read());
  }

  public static void main(String[] args) throws Exception {
    ManagedChannel channel =
        NettyChannelBuilder.forAddress("127.0.0.1", Integer.parseInt(args[0]))
            .usePlaintext()
            .build();
    try {
      HelloRequest unary = request("Java 🌍");
      Greeting reply =
          GreeterGrpc.newBlockingStub(channel)
              .withDeadlineAfter(10, TimeUnit.SECONDS)
              .sayHello(unary);
      check("SayHello", expected(unary), reply);

      var client = GreeterGrpc.newBlockingV2Stub(channel).withDeadlineAfter(10, TimeUnit.SECONDS);
      checkStreams(client, List.of(unary, request("世界"), unary, request("Zoë")));
      checkStreams(client, List.of());
    } finally {
      channel.shutdownNow().awaitTermination(5, TimeUnit.SECONDS);
    }
  }
}
