package com.example.consumer;

import com.example.playground.helloworld.core.proto.GreeterGrpc;
import com.example.playground.helloworld.core.proto.Greeting;
import com.example.playground.helloworld.core.proto.GreetingBatch;
import com.example.playground.helloworld.core.proto.HelloBatch;
import com.example.playground.helloworld.core.proto.HelloRequest;
import io.grpc.stub.StreamObserver;
import java.util.function.Consumer;

final class Echo extends GreeterGrpc.GreeterImplBase {
  private static Greeting echo(HelloRequest request) {
    return Greeting.newBuilder().setMessage(request.getName()).build();
  }

  @Override
  public void sayHello(HelloRequest request, StreamObserver<Greeting> response) {
    response.onNext(echo(request));
    response.onCompleted();
  }

  @Override
  public void listGreetings(HelloBatch input, StreamObserver<Greeting> response) {
    input.getRequestsList().forEach(request -> response.onNext(echo(request)));
    response.onCompleted();
  }

  @Override
  public StreamObserver<HelloRequest> collectGreetings(StreamObserver<GreetingBatch> response) {
    GreetingBatch.Builder batch = GreetingBatch.newBuilder();
    return receive(
        batch::addGreetings,
        () -> {
          response.onNext(batch.build());
          response.onCompleted();
        });
  }

  @Override
  public StreamObserver<HelloRequest> exchangeGreetings(StreamObserver<Greeting> response) {
    return receive(response::onNext, response::onCompleted);
  }

  private static StreamObserver<HelloRequest> receive(Consumer<Greeting> send, Runnable finish) {
    return new StreamObserver<>() {
      @Override
      public void onNext(HelloRequest request) {
        send.accept(echo(request));
      }

      @Override
      public void onError(Throwable error) {
        // The caller has already closed the stream.
      }

      @Override
      public void onCompleted() {
        finish.run();
      }
    };
  }
}
