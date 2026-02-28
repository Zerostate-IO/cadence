# Baseline Verification Snapshot

This report captures local toolchain details, module build status, and test status
for the Subsonic 5.3 codebase. No runtime behavior was modified during this verification.

---


## Snapshot Metadata

- **Generated**: 2026-02-28T21:56:36Z
- **Script**: `scripts/verification/baseline-snapshot.sh`
- **Working Directory**: /Users/legend/projects/subsonic
- **Full Maven Log**: `task-1-maven-output.log`

## 1. Toolchain Information

### 1.1 Java Version

```
```

### 1.2 Maven Version

```
Apache Maven 3.9.12 (848fbb4bf2d427b72bdb2471c22fced7ebd9a7a1)
Maven home: /opt/homebrew/Cellar/maven/3.9.12/libexec
Java version: 25.0.2, vendor: Homebrew, runtime: /opt/homebrew/Cellar/openjdk/25.0.2/libexec/openjdk.jdk/Contents/Home
Default locale: en_US, platform encoding: UTF-8
OS name: "mac os x", version: "26.4", arch: "aarch64", family: "mac"
```

## 2. Module Build Status

Following the module composition from `pom.xml:87-91`:

- subsonic-rest-api (XSD -> JAXB generated classes)
- subsonic-sonos-api (WSDL -> JAXB generated classes)
- subsonic-main (WAR application)

### 2.1 Full Project Compile

**Command**: `mvn compile -DskipTests`

**Result**: FAIL (exit code: 1)

**Output** (last 80 lines, see full log for details):

```
constituent[45]: file:/opt/homebrew/Cellar/maven/3.9.12/libexec/lib/maven-resolver-named-locks-1.9.25.jar
constituent[46]: file:/opt/homebrew/Cellar/maven/3.9.12/libexec/lib/javax.inject-1.jar
constituent[47]: file:/opt/homebrew/Cellar/maven/3.9.12/libexec/lib/httpclient-4.5.14.jar
constituent[48]: file:/opt/homebrew/Cellar/maven/3.9.12/libexec/lib/guava-33.5.0-jre.jar
constituent[49]: file:/opt/homebrew/Cellar/maven/3.9.12/libexec/lib/commons-codec-1.20.0.jar
constituent[50]: file:/opt/homebrew/Cellar/maven/3.9.12/libexec/lib/maven-settings-builder-3.9.12.jar
constituent[51]: file:/opt/homebrew/Cellar/maven/3.9.12/libexec/lib/commons-cli-1.11.0.jar
---------------------------------------------------
Exception in thread "main" java.lang.Error: java.lang.reflect.InvocationTargetException
	at com.sun.tools.xjc.reader.Ring.get(Ring.java:113)
	at com.sun.tools.xjc.reader.xmlschema.BGMBuilder.<init>(BGMBuilder.java:147)
	at com.sun.tools.xjc.reader.xmlschema.BGMBuilder.build(BGMBuilder.java:117)
	at com.sun.tools.xjc.ModelLoader.annotateXMLSchema(ModelLoader.java:425)
	at com.sun.tools.xjc.ModelLoader.load(ModelLoader.java:174)
	at com.sun.tools.xjc.ModelLoader.load(ModelLoader.java:119)
	at org.jvnet.mjiip.v_2_2.XJC22Mojo.loadModel(XJC22Mojo.java:54)
	at org.jvnet.mjiip.v_2_2.XJC22Mojo.doExecute(XJC22Mojo.java:44)
	at org.jvnet.mjiip.v_2_2.XJC22Mojo.doExecute(XJC22Mojo.java:29)
	at org.jvnet.jaxb2.maven2.RawXJC2Mojo.doExecute(RawXJC2Mojo.java:318)
	at org.jvnet.jaxb2.maven2.RawXJC2Mojo.execute(RawXJC2Mojo.java:160)
	at org.apache.maven.plugin.DefaultBuildPluginManager.executeMojo(DefaultBuildPluginManager.java:126)
	at org.apache.maven.lifecycle.internal.MojoExecutor.doExecute2(MojoExecutor.java:328)
	at org.apache.maven.lifecycle.internal.MojoExecutor.doExecute(MojoExecutor.java:316)
	at org.apache.maven.lifecycle.internal.MojoExecutor.execute(MojoExecutor.java:212)
	at org.apache.maven.lifecycle.internal.MojoExecutor.execute(MojoExecutor.java:174)
	at org.apache.maven.lifecycle.internal.MojoExecutor.access$000(MojoExecutor.java:75)
	at org.apache.maven.lifecycle.internal.MojoExecutor$1.run(MojoExecutor.java:162)
	at org.apache.maven.plugin.DefaultMojosExecutionStrategy.execute(DefaultMojosExecutionStrategy.java:39)
	at org.apache.maven.lifecycle.internal.MojoExecutor.execute(MojoExecutor.java:159)
	at org.apache.maven.lifecycle.internal.LifecycleModuleBuilder.buildProject(LifecycleModuleBuilder.java:105)
	at org.apache.maven.lifecycle.internal.LifecycleModuleBuilder.buildProject(LifecycleModuleBuilder.java:73)
	at org.apache.maven.lifecycle.internal.builder.singlethreaded.SingleThreadedBuilder.build(SingleThreadedBuilder.java:53)
	at org.apache.maven.lifecycle.internal.LifecycleStarter.execute(LifecycleStarter.java:118)
	at org.apache.maven.DefaultMaven.doExecute(DefaultMaven.java:261)
	at org.apache.maven.DefaultMaven.doExecute(DefaultMaven.java:173)
	at org.apache.maven.DefaultMaven.execute(DefaultMaven.java:101)
	at org.apache.maven.cli.MavenCli.execute(MavenCli.java:919)
	at org.apache.maven.cli.MavenCli.doMain(MavenCli.java:285)
	at org.apache.maven.cli.MavenCli.main(MavenCli.java:207)
	at java.base/jdk.internal.reflect.DirectMethodHandleAccessor.invoke(DirectMethodHandleAccessor.java:104)
	at java.base/java.lang.reflect.Method.invoke(Method.java:565)
	at org.codehaus.plexus.classworlds.launcher.Launcher.launchEnhanced(Launcher.java:255)
	at org.codehaus.plexus.classworlds.launcher.Launcher.launch(Launcher.java:201)
	at org.codehaus.plexus.classworlds.launcher.Launcher.mainWithExitCode(Launcher.java:361)
	at org.codehaus.plexus.classworlds.launcher.Launcher.main(Launcher.java:314)
Caused by: java.lang.reflect.InvocationTargetException
	at java.base/jdk.internal.reflect.DirectConstructorHandleAccessor.newInstance(DirectConstructorHandleAccessor.java:74)
	at java.base/java.lang.reflect.Constructor.newInstanceWithCaller(Constructor.java:499)
	at java.base/java.lang.reflect.Constructor.newInstance(Constructor.java:483)
	at com.sun.tools.xjc.reader.Ring.get(Ring.java:102)
	... 35 more
Caused by: java.lang.Error: java.lang.reflect.InvocationTargetException
	at com.sun.tools.xjc.reader.Ring.get(Ring.java:113)
	at com.sun.tools.xjc.reader.xmlschema.BindingComponent.getClassSelector(BindingComponent.java:65)
	at com.sun.tools.xjc.reader.xmlschema.ColorBinder.<init>(ColorBinder.java:62)
	at com.sun.tools.xjc.reader.xmlschema.BindGreen.<init>(BindGreen.java:63)
	at java.base/jdk.internal.reflect.DirectConstructorHandleAccessor.newInstance(DirectConstructorHandleAccessor.java:62)
	... 38 more
Caused by: java.lang.reflect.InvocationTargetException
	at java.base/jdk.internal.reflect.DirectConstructorHandleAccessor.newInstance(DirectConstructorHandleAccessor.java:74)
	at java.base/java.lang.reflect.Constructor.newInstanceWithCaller(Constructor.java:499)
	at java.base/java.lang.reflect.Constructor.newInstance(Constructor.java:483)
	at com.sun.tools.xjc.reader.Ring.get(Ring.java:102)
	... 42 more
Caused by: java.lang.NoClassDefFoundError: javax/activation/MimeTypeParseException
	at java.base/java.lang.Class.getDeclaredConstructors0(Native Method)
	at java.base/java.lang.Class.privateGetDeclaredConstructors(Class.java:2985)
	at java.base/java.lang.Class.getConstructor0(Class.java:3180)
	at java.base/java.lang.Class.getDeclaredConstructor(Class.java:2491)
	at com.sun.tools.xjc.reader.Ring.get(Ring.java:100)
	at com.sun.tools.xjc.reader.xmlschema.DefaultClassBinder.<init>(DefaultClassBinder.java:98)
	at com.sun.tools.xjc.reader.xmlschema.ClassSelector.<init>(ClassSelector.java:214)
	at java.base/jdk.internal.reflect.DirectConstructorHandleAccessor.newInstance(DirectConstructorHandleAccessor.java:62)
	... 45 more
Caused by: java.lang.ClassNotFoundException: javax.activation.MimeTypeParseException
	at org.codehaus.plexus.classworlds.strategy.SelfFirstStrategy.loadClass(SelfFirstStrategy.java:42)
	at org.codehaus.plexus.classworlds.realm.ClassRealm.unsynchronizedLoadClass(ClassRealm.java:225)
	at org.codehaus.plexus.classworlds.realm.ClassRealm.loadClass(ClassRealm.java:210)
	at org.codehaus.plexus.classworlds.realm.ClassRealm.loadClass(ClassRealm.java:205)
	... 53 more
```

## 3. Test Status

Test configuration from `subsonic-main/pom.xml:277-281` (JUnit 4.1, test scope).

**Test Classes Found**: 1

### 3.1 Test Execution

**Command**: `mvn test`

**Result**: SKIPPED (compile failed, cannot run tests)

**Output**: (none)

## 4. Summary

| Check | Status |
|-------|--------|
| Full project compile | FAIL |
| Test execution | SKIPPED |

## 5. Root Cause Analysis

### Build Failure Analysis

The build failed during the code generation phase. Based on the error output:

**Primary Issue**: JAXB XJC tool incompatibility with Java 25

- The `maven-jaxb2-plugin` (version 0.8.3) uses JAXB XJC to generate Java classes from XSD schemas
- Error: `java.lang.NoClassDefFoundError: javax/activation/MimeTypeParseException`
- Root Cause: JAXB and Java Activation Framework were removed from the JDK in Java 11+

**Secondary Issue**: HTTP Repository Blocking

- Maven 3.9+ blocks HTTP repositories by default for security
- The pom.xml defines HTTP repositories that are now blocked:
  - `http://download.java.net/maven/2/`
  - `http://teleal.org/m2`

**Impact**: Cannot build the project with modern Java (11+) and Maven (3.9+)

**This is NOT a blocker for the modernization plan** - it is a known compatibility issue
that will be addressed as part of the dependency upgrade tasks.

---

*End of baseline snapshot*
