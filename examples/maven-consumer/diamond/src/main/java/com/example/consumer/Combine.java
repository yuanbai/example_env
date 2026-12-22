package com.example.consumer;

import com.example.playground.diamond.a.proto.A;
import com.example.playground.diamond.b.proto.B;

/** Passes the shared message through two separately published Java APIs. */
public final class Combine {
  private Combine() {}

  public static B fromA(A input) {
    return B.newBuilder().setCommon(input.getCommon()).build();
  }
}
