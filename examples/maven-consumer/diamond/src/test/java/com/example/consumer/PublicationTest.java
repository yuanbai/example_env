package com.example.consumer;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;

import java.io.IOException;
import java.lang.module.ModuleDescriptor.Version;
import java.net.URI;
import java.nio.file.Path;
import java.util.HashSet;
import java.util.Locale;
import java.util.Set;
import java.util.jar.JarFile;
import javax.xml.parsers.DocumentBuilderFactory;
import javax.xml.xpath.XPathFactory;
import org.junit.jupiter.api.Test;

/** Verify the original publications before Maven's dependency management hides version skew. */
class PublicationTest {
  private static final Path REPO =
      Path.of(URI.create(System.getProperty("fixture.repository"))).resolve("com/example");

  private static Path artifact(String name, String version, String suffix) {
    return REPO.resolve(name).resolve(version).resolve(name + "-" + version + suffix);
  }

  private static void checkJar(Path path, String type, String suffix) throws IOException {
    String prefix = "com/example/playground/diamond/" + type.toLowerCase(Locale.ROOT) + "/proto/";
    Set<String> entries = new HashSet<>();
    try (var jar = new JarFile(path.toFile())) {
      for (var entry : jar.stream().toList()) {
        String name = entry.getName();
        if (entry.isDirectory() || name.equals("META-INF/MANIFEST.MF")) {
          continue;
        }
        assertTrue(name.startsWith(prefix) && name.endsWith(suffix), path + " bundles " + name);
        assertTrue(entries.add(name), path + " duplicates " + name);
      }
    }
    assertTrue(entries.contains(prefix + type + suffix), path.toString());
  }

  private static void checkPublication(String type, String version) throws IOException {
    String name = type.toLowerCase(Locale.ROOT) + "-proto";
    checkJar(artifact(name, version, ".jar"), type, ".class");
    checkJar(artifact(name, version, "-sources.jar"), type, ".java");
  }

  private static String requestedCommon(String type) throws Exception {
    String owner = type.toLowerCase(Locale.ROOT);
    String version = System.getProperty("fixture." + owner);
    checkPublication(type, version);
    Path pom = artifact(owner + "-proto", version, ".pom");
    var factory = DocumentBuilderFactory.newInstance();
    factory.setFeature("http://apache.org/xml/features/disallow-doctype-decl", true);
    var document = factory.newDocumentBuilder().parse(pom.toFile());
    String dependency =
        "/project/dependencies/dependency[groupId='com.example' and artifactId='common-proto'"
            + " and (not(scope) or scope='compile')]";
    var xpath = XPathFactory.newInstance().newXPath();
    assertEquals("1", xpath.evaluate("count(" + dependency + ")", document), pom.toString());
    String requested = xpath.evaluate(dependency + "/version", document);
    assertTrue(requested.matches("[0-9]+[.][0-9]+[.][0-9]+"), pom.toString());
    checkPublication("Common", requested);
    return requested;
  }

  @Test
  void usesHighestRequestedReleaseOfOneMajor() throws Exception {
    String a = requestedCommon("A");
    String b = requestedCommon("B");
    assertEquals(a.split("[.]")[0], b.split("[.]")[0], "Incompatible common-proto majors");
    String highest = Version.parse(a).compareTo(Version.parse(b)) >= 0 ? a : b;
    assertEquals(highest, System.getProperty("fixture.common"), "Pin the highest requested C");
  }
}
