package com.example.playground.helloworld;

import com.example.playground.helloworld.common.proto.Delivery;
import com.example.playground.helloworld.common.proto.Person;
import com.example.playground.helloworld.core.proto.Greeting;
import com.google.protobuf.Timestamp;
import java.time.Instant;

/** Builds and renders greetings using the generated Java API. */
public final class Greetings {
  private Greetings() {}

  public static Greeting create(String recipient, Instant sentAt) {
    return Greeting.newBuilder()
        .setMessage("Hello")
        .setDelivery(
            Delivery.newBuilder()
                .setRecipient(Person.newBuilder().setName(recipient))
                .setSentAt(
                    Timestamp.newBuilder()
                        .setSeconds(sentAt.getEpochSecond())
                        .setNanos(sentAt.getNano())))
        .build();
  }

  public static String render(Greeting greeting) {
    return greeting.getMessage() + ", " + greeting.getDelivery().getRecipient().getName() + "!";
  }
}
