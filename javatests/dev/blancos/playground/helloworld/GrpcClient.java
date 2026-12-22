package dev.blancos.playground.helloworld;

import dev.blancos.playground.helloworld.core.proto.GreeterGrpc;
import dev.blancos.playground.helloworld.core.proto.Greeting;
import dev.blancos.playground.helloworld.core.proto.HelloRequest;
import io.grpc.ManagedChannel;
import io.grpc.netty.NettyChannelBuilder;
import java.time.Instant;
import java.util.concurrent.TimeUnit;

/** Calls the Go test server and verifies the complete greeting with the generated Java client. */
public final class GrpcClient {
  private GrpcClient() {}

  public static void main(String[] args) throws Exception {
    ManagedChannel channel =
        NettyChannelBuilder.forAddress("127.0.0.1", Integer.parseInt(args[0]))
            .usePlaintext()
            .build();
    try {
      HelloRequest request = HelloRequest.newBuilder().setName("Java 🌍").build();
      Greeting reply =
          GreeterGrpc.newBlockingStub(channel)
              .withDeadlineAfter(10, TimeUnit.SECONDS)
              .sayHello(request);
      Greeting expected =
          Greetings.create(request.getName(), Instant.ofEpochSecond(1700000000L, 123456789));
      if (!expected.equals(reply)) {
        throw new AssertionError("SayHello returned " + reply + ", expected " + expected);
      }
    } finally {
      channel.shutdownNow().awaitTermination(5, TimeUnit.SECONDS);
    }
  }
}
