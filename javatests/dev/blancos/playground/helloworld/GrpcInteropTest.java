package dev.blancos.playground.helloworld;

import dev.blancos.playground.helloworld.core.proto.GreeterGrpc;
import dev.blancos.playground.helloworld.core.proto.Greeting;
import dev.blancos.playground.helloworld.core.proto.HelloRequest;
import io.grpc.Server;
import io.grpc.netty.NettyServerBuilder;
import io.grpc.stub.StreamObserver;
import java.net.InetSocketAddress;
import java.time.Instant;
import java.util.concurrent.TimeUnit;

/** Exercises generated Java and Go stubs over a real loopback HTTP/2 connection. */
public final class GrpcInteropTest {
  private GrpcInteropTest() {}

  private static final class Greeter extends GreeterGrpc.GreeterImplBase {
    @Override
    public void sayHello(HelloRequest request, StreamObserver<Greeting> response) {
      Instant sentAt = Instant.ofEpochSecond(1700000000L, 123456789);
      response.onNext(Greetings.create(request.getName(), sentAt));
      response.onCompleted();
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
