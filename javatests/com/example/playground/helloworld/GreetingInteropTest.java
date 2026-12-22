package com.example.playground.helloworld;

import com.example.playground.helloworld.core.proto.Greeting;
import java.time.Instant;

/** Exchanges binary Protobuf messages with the Go test program. */
public final class GreetingInteropTest {
  private GreetingInteropTest() {}

  public static void main(String[] args) throws Exception {
    Greeting request = Greetings.create("Go 🌏", Instant.ofEpochSecond(1700000000L, 123456789));
    Process go = new ProcessBuilder(args[0]).redirectError(ProcessBuilder.Redirect.INHERIT).start();
    try (var stdin = go.getOutputStream()) {
      request.writeTo(stdin);
    }

    Greeting reply;
    try (var stdout = go.getInputStream()) {
      reply = Greeting.parseFrom(stdout);
    }
    if (go.waitFor() != 0) {
      throw new AssertionError("Go failed to validate the greeting or write its response");
    }

    Greeting expected = Greetings.create("Java 🌍", Instant.ofEpochSecond(1700000001L, 987654321));
    if (!expected.equals(reply)) {
      throw new AssertionError("Unexpected greeting from Go: " + reply);
    }
    if (!Greetings.render(reply).equals("Hello, Java 🌍!")) {
      throw new AssertionError("Unexpected Java rendering of the Go greeting");
    }
  }
}
