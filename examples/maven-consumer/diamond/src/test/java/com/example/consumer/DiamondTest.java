package com.example.consumer;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertNotNull;
import static org.junit.jupiter.api.Assertions.assertNull;
import static org.junit.jupiter.api.Assertions.assertSame;
import static org.junit.jupiter.api.Assertions.assertTrue;

import com.example.playground.diamond.a.proto.A;
import com.example.playground.diamond.b.proto.B;
import com.example.playground.diamond.common.proto.Common;
import java.util.Collections;
import org.junit.jupiter.api.Test;

class DiamondTest {
  @Test
  void loadsOneCommonFromTheManagedRelease() throws Exception {
    String resource = Common.class.getName().replace('.', '/') + ".class";
    var copies = Collections.list(Common.class.getClassLoader().getResources(resource));
    assertEquals(1, copies.size(), copies::toString);
    String jar = "common-proto-" + System.getProperty("fixture.common") + ".jar!/";
    assertTrue(copies.getFirst().toString().contains(jar), copies::toString);
    assertSame(Common.getDescriptor(), A.getDescriptor().findFieldByName("common").getMessageType());
    assertSame(Common.getDescriptor(), B.getDescriptor().findFieldByName("common").getMessageType());
  }

  @Test
  void roundTripsAcrossBothBranches() throws Exception {
    var payload = Common.newBuilder().setId("shared-42");
    // The same consumer also compiles against the 1.2 release without this field.
    var label = Common.getDescriptor().findFieldByName("label");
    if ("1.2.0".equals(System.getProperty("fixture.common"))) {
      assertNull(label);
    } else {
      assertNotNull(label);
      payload.setField(label, "世界");
    }

    A a = A.newBuilder().setCommon(payload).build();
    B b = Combine.fromA(A.parseFrom(a.toByteArray()));
    Common decoded = B.parseFrom(b.toByteArray()).getCommon();
    assertEquals(payload.build(), decoded);
    if (label != null) {
      assertEquals("世界", Common.class.getMethod("getLabel").invoke(decoded));
    }
  }
}
