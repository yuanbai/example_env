package com.example.consumer;

import static java.util.concurrent.TimeUnit.SECONDS;
import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertNull;
import static org.junit.jupiter.api.Assertions.assertTrue;

import com.example.playground.helloworld.core.proto.GreeterGrpc;
import com.example.playground.helloworld.core.proto.Greeting;
import com.example.playground.helloworld.core.proto.HelloBatch;
import com.example.playground.helloworld.core.proto.HelloRequest;
import io.grpc.ManagedChannel;
import io.grpc.ManagedChannelBuilder;
import io.grpc.Server;
import io.grpc.netty.shaded.io.grpc.netty.NettyServerBuilder;
import java.net.InetSocketAddress;
import java.util.List;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.Timeout;

class GrpcTest {
  @Test
  @Timeout(25)
  void callsPublishedServiceOverLoopback() throws Exception {
    Server server =
        NettyServerBuilder.forAddress(new InetSocketAddress("127.0.0.1", 0))
            .addService(new Echo())
            .build()
            .start();
    try {
      ManagedChannel channel =
          ManagedChannelBuilder.forAddress("127.0.0.1", server.getPort()).usePlaintext().build();
      try {
        exercise(GreeterGrpc.newBlockingV2Stub(channel).withDeadlineAfter(10, SECONDS));
      } finally {
        channel.shutdownNow().awaitTermination(5, SECONDS);
      }
    } finally {
      server.shutdownNow().awaitTermination(5, SECONDS);
    }
  }

  private static void exercise(GreeterGrpc.GreeterBlockingV2Stub client) throws Exception {
    List<String> names = List.of("Maven", "世界");
    List<HelloRequest> requests =
        names.stream().map(name -> HelloRequest.newBuilder().setName(name).build()).toList();
    assertEquals(names.getFirst(), client.sayHello(requests.getFirst()).getMessage());

    var list = client.listGreetings(HelloBatch.newBuilder().addAllRequests(requests).build());
    for (String name : names) {
      assertEquals(name, list.read().getMessage());
    }
    assertNull(list.read());

    var collect = client.collectGreetings();
    for (HelloRequest request : requests) {
      assertTrue(collect.write(request));
    }
    collect.halfClose();
    var replies = collect.read().getGreetingsList();
    assertEquals(names, replies.stream().map(Greeting::getMessage).toList());
    assertNull(collect.read());

    var exchange = client.exchangeGreetings();
    for (HelloRequest request : requests) {
      assertTrue(exchange.write(request));
      assertEquals(request.getName(), exchange.read().getMessage());
    }
    exchange.halfClose();
    assertNull(exchange.read());
  }
}
