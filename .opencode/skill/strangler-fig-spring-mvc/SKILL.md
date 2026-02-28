---
name: strangler-fig-spring-mvc
description: |
  Implements the Strangler Fig Pattern for incrementally extracting endpoints from a 
  monolithic Spring MVC MultiActionController into focused, testable service classes.
  
  Use when:
  - Migrating from MultiActionController to individual handlers
  - Extracting endpoints from a monolithic REST controller
  - Need to maintain backward compatibility during migration
  - Working with Spring 2.5.6 XML configuration
  - Using reflection-based handler routing

# Strangler Fig Pattern for Spring MVC

## Problem

You have a monolithic `MultiActionController` handling many endpoints and need to 
incrementally extract individual endpoints into focused service classes without 
breaking existing clients or modifying the legacy controller.

## Context / Trigger Conditions

- Spring MVC 2.5.6 with XML configuration
- Existing `MultiActionController` with 30+ endpoint methods
- Need to preserve exact response format during migration
- No modification allowed to legacy controller (safety constraint)
- Ability to toggle routing per-endpoint via configuration

## Solution

### Step 1: Create Edge Layer Controller

Create a `CompatibilityEdge` controller that intercepts all requests:

```java
public class CompatibilityEdge extends MultiActionController {
    private CompatibilityConfig config;
    private Object legacyController;
    private Map<String, Object> extractedHandlers;
    
    protected ModelAndView routeRequest(HttpServletRequest request, 
                                        HttpServletResponse response,
                                        String methodName, Object... args) throws Exception {
        RouteTarget target = config.getTarget(methodName);
        
        if (target == RouteTarget.EXTRACTED) {
            return routeToExtracted(methodName, request, response, args);
        } else {
            return routeToLegacy(methodName, request, response, args);
        }
    }
    
    // All endpoint methods delegate to routeRequest
    public ModelAndView getMusicFolders(HttpServletRequest request, 
                                         HttpServletResponse response) throws Exception {
        return routeRequest(request, response, "getMusicFolders");
    }
    
    // Reflection-based legacy routing
    protected ModelAndView routeToLegacy(String methodName, 
                                         HttpServletRequest request,
                                         HttpServletResponse response, 
                                         Object... args) throws Exception {
        Method method = findMethod(legacyController.getClass(), methodName, 
                                   HttpServletRequest.class, HttpServletResponse.class);
        return (ModelAndView) method.invoke(legacyController, request, response);
    }
    
    // Extracted handler routing (writes directly to response)
    protected ModelAndView routeToExtracted(String methodName, 
                                            HttpServletRequest request,
                                            HttpServletResponse response, 
                                            Object... args) throws Exception {
        Object handler = extractedHandlers.get(methodName);
        Method method = findMethod(handler.getClass(), methodName, 
                                   HttpServletRequest.class, HttpServletResponse.class);
        method.invoke(handler, request, response);
        return null; // Extracted handlers write directly to response
    }
    
    // Spring property setter
    public void setExtractedHandlers(Map<String, Object> handlers) {
        if (handlers != null) {
            this.extractedHandlers.putAll(handlers);
        }
    }
}
```

### Step 2: Create Extracted Service Class

```java
public class MusicFoldersService {
    private SecurityService securityService;
    private SettingsService settingsService;
    private final JAXBWriter jaxbWriter = new JAXBWriter();
    
    public void getMusicFolders(HttpServletRequest request, 
                                 HttpServletResponse response) throws Exception {
        MusicFolders musicFolders = new MusicFolders();
        String username = securityService.getCurrentUsername(request);
        
        for (MusicFolder folder : settingsService.getMusicFoldersForUser(username)) {
            org.subsonic.restapi.MusicFolder mf = new org.subsonic.restapi.MusicFolder();
            mf.setId(folder.getId());
            mf.setName(folder.getName());
            musicFolders.getMusicFolder().add(mf);
        }
        
        Response res = jaxbWriter.createResponse(true);
        res.setMusicFolders(musicFolders);
        jaxbWriter.writeResponse(request, response, res);
    }
    
    // Spring property setters
    public void setSecurityService(SecurityService service) { this.securityService = service; }
    public void setSettingsService(SettingsService service) { this.settingsService = service; }
}
```

### Step 3: Configure Spring XML

```xml
<!-- Compatibility configuration -->
<bean id="compatibilityConfig" class="net.sourceforge.subsonic.compat.CompatibilityConfig"/>

<!-- Edge layer with handler registration -->
<bean id="compatibilityEdge" class="net.sourceforge.subsonic.compat.CompatibilityEdge" 
      init-method="init">
    <property name="config" ref="compatibilityConfig"/>
    <property name="legacyController" ref="restController"/>
    <property name="extractedHandlers">
        <map>
            <entry key="getMusicFolders" value-ref="musicFoldersService"/>
        </map>
    </property>
</bean>

<!-- Extracted handler -->
<bean id="musicFoldersService" class="net.sourceforge.subsonic.compat.MusicFoldersService">
    <property name="securityService" ref="securityService"/>
    <property name="settingsService" ref="settingsService"/>
</bean>

<!-- Route all requests through edge layer -->
<bean id="urlMapping" class="org.springframework.web.servlet.handler.SimpleUrlHandlerMapping">
    <property name="mappings">
        <props>
            <prop key="/rest/**">compatibilityEdge</prop>
        </props>
    </property>
</bean>
```

### Step 4: Enable Per-Endpoint Routing

Default: All routes to LEGACY (transparent pass-through)
```properties
compat.route.getMusicFolders=LEGACY
```

To switch to extracted handler:
```properties
compat.route.getMusicFolders=EXTRACTED
```

## Verification

1. Default routing should be LEGACY (verify legacy controller handles request)
2. With EXTRACTED routing, response format must match exactly
3. Contract tests should pass for both LEGACY and EXTRACTED modes
4. No modification to legacy controller

## Example

```bash
# Verify handler is registered
grep -n "getMusicFolders" subsonic-servlet.xml

# Verify routing config
grep -n "compat.route" application.properties

# Test extraction
curl -u user:pass "http://localhost:8080/rest/getMusicFolders.view?v=1.13.0&c=test"
```

## Notes

1. **JAXBWriter Pattern**: Create as instance field (matches legacy controller pattern)
2. **No Request Wrapping**: Extracted handlers don't need wrapRequest() calls
3. **Direct Response Writing**: Handlers write to HttpServletResponse, return null ModelAndView
4. **Reflection for Flexibility**: Allows loose coupling between edge and handlers
5. **Spring 2.5.6 Compatibility**: Uses property injection, no annotations

## Key Design Decisions

| Decision | Rationale |
|----------|-----------|
| Reflection-based routing | Preserves method signatures, enables gradual extraction |
| Map injection for handlers | Easy to add new extracted handlers without code changes |
| Per-endpoint routing config | Feature-flag style for safe rollout |
| Direct response writing | Matches legacy pattern, maintains compatibility |

## References

- Strangler Fig Pattern: https://martinfowler.com/bliki/StranglerFigApplication.html
- Spring 2.5.6 Map injection: https://docs.spring.io/spring-framework/docs/2.5.6/reference/beans.html
