package com.example.consumer;

import com.example.playground.helloworld.common.proto.Delivery;
import com.example.playground.helloworld.common.proto.Person;
import com.example.playground.helloworld.core.proto.Greeting;
import com.example.playground.helloworld.core.proto.GreetingBatch;
import com.google.protobuf.Timestamp;
import java.time.Instant;

/** A message-only consumer of the published schemas. */
public final class Greetings {
  private Greetings() {}

  public static GreetingBatch create(String name, Instant sentAt) {
    Timestamp time =
        Timestamp.newBuilder()
            .setSeconds(sentAt.getEpochSecond())
            .setNanos(sentAt.getNano())
            .build();
    Delivery delivery =
        Delivery.newBuilder()
            .setRecipient(Person.newBuilder().setName(name))
            .setSentAt(time)
            .build();
    return GreetingBatch.newBuilder()
        .addGreetings(Greeting.newBuilder().setMessage("Hello").setDelivery(delivery))
        .build();
  }
}
