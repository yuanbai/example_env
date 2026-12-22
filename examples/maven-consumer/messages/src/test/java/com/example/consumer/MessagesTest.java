package com.example.consumer;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;

import com.example.playground.helloworld.core.proto.GreetingBatch;
import java.time.Instant;
import org.junit.jupiter.api.Test;

class MessagesTest {
  @Test
  void roundTripsAllFourSchemasWithoutGrpc() throws Exception {
    assertThrows(ClassNotFoundException.class, () -> Class.forName("io.grpc.Channel"));
    GreetingBatch batch = Greetings.create("世界", Instant.ofEpochSecond(1700000000L, 123456789));
    GreetingBatch decoded = GreetingBatch.parseFrom(batch.toByteArray());
    assertEquals(batch, decoded);
    assertEquals("世界", decoded.getGreetings(0).getDelivery().getRecipient().getName());
    assertEquals(123456789, decoded.getGreetings(0).getDelivery().getSentAt().getNanos());
  }
}
