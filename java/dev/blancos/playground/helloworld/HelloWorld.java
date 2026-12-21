package dev.blancos.playground.helloworld;

import java.time.Instant;

/** Prints a greeting constructed with the Java Protobuf library. */
public final class HelloWorld {
  private HelloWorld() {}

  public static void main(String[] args) {
    System.out.println(Greetings.render(Greetings.create("blancos_env", Instant.now())));
  }
}
