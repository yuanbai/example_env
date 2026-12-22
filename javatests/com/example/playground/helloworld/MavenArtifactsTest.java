package com.example.playground.helloworld;

import java.io.File;
import java.io.IOException;
import java.util.HashMap;
import java.util.HashSet;
import java.util.Map;
import java.util.Set;
import java.util.jar.JarFile;
import javax.xml.parsers.DocumentBuilderFactory;
import org.w3c.dom.Element;

/** Checks the actual export files without publishing or resolving anything from Maven. */
public final class MavenArtifactsTest {
  private static final String PREFIX = "com/example/playground/helloworld/";
  private static final String STUB = "core/proto/GreeterGrpc";

  private MavenArtifactsTest() {}

  private static Set<String> types(String path, String suffix) throws IOException {
    Set<String> types = new HashSet<>();
    Set<String> entries = new HashSet<>();
    try (JarFile jar = new JarFile(path)) {
      for (var entry : jar.stream().toList()) {
        String name = entry.getName();
        if (entry.isDirectory() || name.equals("META-INF/MANIFEST.MF")) {
          continue;
        }
        if (!name.startsWith(PREFIX) || !name.endsWith(suffix) || !entries.add(name)) {
          throw new AssertionError("Unexpected or duplicate entry in " + path + ": " + name);
        }
        String type = name.substring(PREFIX.length(), name.length() - suffix.length());
        types.add(type.split("[$]", 2)[0]);
      }
    }
    return types;
  }

  private static String field(Element element, String name) {
    return element.getElementsByTagName(name).item(0).getTextContent();
  }

  private static String checkPom(String path, String artifact, Map<String, String> expected)
      throws Exception {
    var parser = DocumentBuilderFactory.newInstance().newDocumentBuilder();
    Element pom = parser.parse(new File(path)).getDocumentElement();
    if (!field(pom, "groupId").equals("com.example")
        || !field(pom, "artifactId").equals(artifact)) {
      throw new AssertionError("Unexpected Maven coordinates in " + path);
    }
    var nodes = pom.getElementsByTagName("dependency");
    Map<String, String> actual = new HashMap<>();
    for (int i = 0; i < nodes.getLength(); i++) {
      Element dep = (Element) nodes.item(i);
      String key = field(dep, "groupId") + ":" + field(dep, "artifactId");
      if (dep.getElementsByTagName("scope").getLength() > 0
          && !field(dep, "scope").equals("compile")) {
        throw new AssertionError(key + " must be available at compile time");
      }
      actual.put(key, field(dep, "version"));
    }
    if (nodes.getLength() != expected.size() || !actual.equals(expected)) {
      throw new AssertionError(artifact + " dependencies: " + actual + ", expected " + expected);
    }
    return field(pom, "version");
  }

  public static void main(String[] args) throws Exception {
    Set<String> messages = types(args[0], ".class");
    Set<String> required =
        Set.of(
            "common/proto/Person",
            "common/proto/Delivery",
            "core/proto/Greeting",
            "core/proto/HelloRequest",
            "core/proto/HelloBatch",
            "core/proto/GreetingBatch");
    if (!messages.containsAll(required)
        || messages.contains(STUB)
        || !messages.equals(types(args[1], ".java"))) {
      throw new AssertionError("Unexpected message classes or sources: " + messages);
    }
    if (!types(args[3], ".class").equals(Set.of(STUB))
        || !types(args[4], ".java").equals(Set.of(STUB))) {
      throw new AssertionError("The gRPC artifact must contain only GreeterGrpc and its nested types");
    }

    String version =
        checkPom(args[2], "helloworld-proto", Map.of("com.google.protobuf:protobuf-java", "4.37.1"));
    String grpcVersion =
        checkPom(
            args[5],
            "helloworld-grpc",
            Map.of(
                "com.example:helloworld-proto", version,
                "io.grpc:grpc-api", "1.86.0",
                "io.grpc:grpc-protobuf", "1.86.0",
                "io.grpc:grpc-stub", "1.86.0"));
    if (!version.equals(grpcVersion)) {
      throw new AssertionError("Message and gRPC versions must match");
    }
  }
}
