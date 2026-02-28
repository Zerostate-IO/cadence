# Task 14: Routing Flag & Rollback Procedure

**Completion Date**: 2026-02-28
**Task**: Add explicit feature-flag routing controls (legacy/extracted) for selected endpoint(s), plus documented one-step rollback procedure and automated rollback verification test.

---

## 1. Created Artifacts

### 1.1 RoutingFlag.java
- **Path**: `subsonic-main/src/main/java/net/sourceforge/subsonic/compat/RoutingFlag.java`
- **Lines**: 222 lines
- **Purpose**: Feature flag class for explicit routing control

### 1.2 CompatibilityConfig Enhancement
- **Path**: `subsonic-main/src/main/java/net/sourceforge/subsonic/compat/CompatibilityConfig.java`
- **Changes**:
  - Added `getRoutingFlag()` method
  - Added `setRouteTarget(endpoint, target)` alias method
  - Added `getRouteTarget(endpoint)` alias method

### 1.3 RollbackVerificationTest.java
- **Path**: `subsonic-main/src/test/java/net/sourceforge/subsonic/compat/RollbackVerificationTest.java`
- **Lines**: 329 lines
- **Purpose**: Automated verification of rollback procedure

---

## 2. Rollback Procedure

### 2.1 One-Step Rollback Command

```java
// Option 1: Via RoutingFlag (recommended)
compatibilityConfig.getRoutingFlag().rollback("getMusicFolders");

// Option 2: Via CompatibilityConfig alias method
compatibilityConfig.setRouteTarget("getMusicFolders", RouteTarget.LEGACY);

// Option 3: Via CompatibilityConfig original method
compatibilityConfig.setTarget("getMusicFolders", RouteTarget.LEGACY);
```

### 2.2 Rollback All Endpoints

```java
// One-step rollback for ALL endpoints
compatibilityConfig.getRoutingFlag().rollbackAll();
```

### 2.3 Rollback Characteristics

| Characteristic | Value |
|----------------|-------|
| **Steps Required** | 1 (single method call) |
| **Restart Required** | No |
| **Takes Effect** | Immediately |
| **Safe/Idempotent** | Yes (calling multiple times is safe) |
| **Authentication Impact** | None (auth invariants preserved) |

### 2.4 Rollback Verification

After rollback, verify the route is restored:

```java
// Verify rollback succeeded
boolean isLegacy = compatibilityConfig.getRoutingFlag().isLegacy("getMusicFolders");
// or
RouteTarget target = compatibilityConfig.getRouteTarget("getMusicFolders");
assert target == RouteTarget.LEGACY;
```

---

## 3. RoutingFlag API Reference

### 3.1 Control Methods

| Method | Description |
|--------|-------------|
| `enableExtracted(endpoint)` | Route endpoint to extracted handler |
| `enableLegacy(endpoint)` | Route endpoint to legacy handler |
| `rollback(endpoint)` | Rollback endpoint to LEGACY (primary rollback method) |
| `rollbackAll()` | Rollback ALL endpoints to LEGACY |
| `reset(endpoint)` | Remove override, revert to default |

### 3.2 Query Methods

| Method | Description |
|--------|-------------|
| `isExtracted(endpoint)` | Check if endpoint uses EXTRACTED handler |
| `isLegacy(endpoint)` | Check if endpoint uses LEGACY handler |
| `getRouteTarget(endpoint)` | Get current RouteTarget for endpoint |
| `hasAnyExtractedRoutes()` | Check if any endpoint uses EXTRACTED |
| `getExtractedRouteCount()` | Count of endpoints using EXTRACTED |

### 3.3 Factory Method

```java
RoutingFlag flag = RoutingFlag.forConfig(compatibilityConfig);
```

---

## 4. Test Coverage

### 4.1 RollbackVerificationTest Methods

| Test Method | Purpose |
|-------------|---------|
| `testRollbackProcedureRestoresLegacyRoute` | Primary rollback verification |
| `testRollbackIsImmediateNoRestartRequired` | Verify immediate effect |
| `testRollbackViaConfigSetRouteTarget` | Alternative rollback path |
| `testRollbackViaConfigSetTarget` | Alternative rollback path |
| `testRollbackAllEndpoints` | Multi-endpoint rollback |
| `testSelectiveRollbackDoesNotAffectOtherEndpoints` | Rollback isolation |
| `testRollbackWhenAlreadyLegacyIsSafe` | Idempotent behavior |
| `testMultipleRollbackCallsAreSafe` | Idempotent behavior |
| `testResetRemovesOverride` | Reset behavior |
| `testRoutingFlagFactoryMethod` | Factory validation |
| `testRoutingFlagRejectsNullConfig` | Null check validation |
| `testRoundTripEnableRollback` | Multiple enable/rollback cycles |

### 4.2 Test Pattern

Each test follows this pattern:
1. Start with known state (LEGACY)
2. Enable EXTRACTED routing
3. Execute rollback
4. Verify LEGACY routing is restored
5. Verify immediate effect (no restart needed)

---

## 5. Integration Points

### 5.1 CompatibilityConfig Integration

```xml
<!-- subsonic-servlet.xml -->
<bean id="compatibilityConfig" class="net.sourceforge.subsonic.compat.CompatibilityConfig">
    <!-- Default: all routes to LEGACY (pure pass-through mode) -->
</bean>

<bean id="compatibilityEdge" class="net.sourceforge.subsonic.compat.CompatibilityEdge" init-method="init">
    <property name="config" ref="compatibilityConfig"/>
    <property name="legacyController" ref="restController"/>
    <property name="extractedHandlers">
        <map>
            <entry key="getMusicFolders" value-ref="musicFoldersService"/>
        </map>
    </property>
</bean>
```

### 5.2 Runtime Access

```java
// Access via Spring bean
CompatibilityConfig config = (CompatibilityConfig) 
    applicationContext.getBean("compatibilityConfig");

// Get RoutingFlag
RoutingFlag flag = config.getRoutingFlag();

// Enable extracted route
flag.enableExtracted("getMusicFolders");

// Rollback if needed
flag.rollback("getMusicFolders");
```

---

## 6. Auth Invariants Preserved

Per Task 4 requirements, authentication behavior is NOT modified:

- REST auth dual-mode preserved (password OR token)
- Token auth calculation unchanged (MD5)
- Version check logic unchanged
- Filter chain unchanged
- Role constraints unchanged
- Error codes unchanged

---

## 7. Production Deployment Notes

### 7.1 Default Behavior
All routes default to LEGACY. No behavior change when RoutingFlag is introduced.

### 7.2 Rollback Triggers
Consider rollback when:
- Extracted handler returns incorrect responses
- Performance degradation observed
- Error rate increases
- Contract tests fail in production

### 7.3 Monitoring
Monitor via:
- `config.hasExtractedRoutes()` - Check if any routes are EXTRACTED
- `config.getExtractedRouteCount()` - Count of EXTRACTED routes
- CompatibilityEdge init log - Shows configured routes

---

## 8. Verification

```bash
# Verify RoutingFlag.java exists
ls -la subsonic-main/src/main/java/net/sourceforge/subsonic/compat/RoutingFlag.java

# Verify RollbackVerificationTest.java exists
ls -la subsonic-main/src/test/java/net/sourceforge/subsonic/compat/RollbackVerificationTest.java

# Verify CompatibilityConfig has getRoutingFlag method
grep -n "getRoutingFlag" subsonic-main/src/main/java/net/sourceforge/subsonic/compat/CompatibilityConfig.java

# Verify Rollback Procedure documented
grep -n "Rollback Procedure" .sisyphus/evidence/task-14-routing-rollback.md
```

---

## 9. Summary

Successfully implemented:
- [x] `RoutingFlag.java` - Feature flag control class (222 lines)
- [x] Enhanced `CompatibilityConfig.java` with runtime flag switching
- [x] One-step rollback procedure documented
- [x] `RollbackVerificationTest.java` - Automated rollback verification (329 lines)
- [x] No restart required for rollback
- [x] Authentication behavior unchanged
- [x] Evidence file created
