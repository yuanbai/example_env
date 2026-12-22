package com.example.playground.helloworld;

import com.example.playground.helloworld.core.proto.GreeterGrpc;
import com.example.playground.helloworld.core.proto.Greeting;
import com.example.playground.helloworld.core.proto.GreetingBatch;
import com.example.playground.helloworld.core.proto.HelloBatch;
import com.example.playground.helloworld.core.proto.HelloRequest;
import io.grpc.Server;
import io.grpc.netty.NettyServerBuilder;
import io.grpc.stub.StreamObserver;
import java.net.InetSocketAddress;
import java.time.Instant;
import java.util.concurrent.TimeUnit;
import java.util.function.Consumer;

/** Exercises generated Java and Go stubs over a real loopback HTTP/2 connection. */
public final class GrpcInteropTest {
  private GrpcInteropTest() {}

  private static final class Greeter extends GreeterGrpc.GreeterImplBase {
    private static Greeting greetingFor(HelloRequest request) {
      return Greetings.create(request.getName(), Instant.ofEpochSecond(1700000000L, 123456789));
    }

    @Override
    public void sayHello(HelloRequest request, StreamObserver<Greeting> response) {
      response.onNext(greetingFor(request));
      response.onCompleted();
    }

    @Override
    public void listGreetings(HelloBatch batch, StreamObserver<Greeting> response) {
      for (HelloRequest request : batch.getRequestsList()) {
        response.onNext(greetingFor(request));
      }
      response.onCompleted();
    }

    @Override
    public StreamObserver<HelloRequest> collectGreetings(StreamObserver<GreetingBatch> response) {
      GreetingBatch.Builder batch = GreetingBatch.newBuilder();
      return requests(
          request -> batch.addGreetings(greetingFor(request)),
          () -> {
            response.onNext(batch.build());
            response.onCompleted();
          });
    }

    @Override
    public StreamObserver<HelloRequest> exchangeGreetings(StreamObserver<Greeting> response) {
      return requests(request -> response.onNext(greetingFor(request)), response::onCompleted);
    }

    private static StreamObserver<HelloRequest> requests(
        Consumer<HelloRequest> receive, Runnable finish) {
      return new StreamObserver<>() {
        @Override
        public void onNext(HelloRequest request) {
          receive.accept(request);
        }

        @Override
        public void onError(Throwable error) {
          // A cancelled call is already closed. Discard any partial batch.
        }

        @Override
        public void onCompleted() {
          finish.run();
        }
      };
    }
  }

  public static void main(String[] args) throws Exception {
    Server server =
        NettyServerBuilder.forAddress(new InetSocketAddress("127.0.0.1", 0))
            .addService(new Greeter())
            .build()
            .start();
    try {
      String address = "127.0.0.1:" + server.getPort();
      Process client = new ProcessBuilder(args[0], address).inheritIO().start();
      try {
        if (!client.waitFor(20, TimeUnit.SECONDS)) {
          throw new AssertionError("Go gRPC client timed out");
        }
        if (client.exitValue() != 0) {
          throw new AssertionError("Go gRPC client exited with " + client.exitValue());
        }
      } finally {
        if (client.isAlive()) {
          client.destroyForcibly();
        }
      }
    } finally {
      server.shutdownNow().awaitTermination(5, TimeUnit.SECONDS);
    }
  }
}
