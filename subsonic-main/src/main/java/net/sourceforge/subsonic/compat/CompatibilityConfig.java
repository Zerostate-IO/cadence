/*
 * This file is part of Subsonic.
 *
 * Subsonic is free software: you can redistribute it and/or modify
 * it under the terms of the GNU General Public License as published by
 * the Free Software Foundation, either version 3 of the License, or
 * (at your option) any later version.
 *
 * Subsonic is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 * GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License
 * along with Subsonic.  If not, see <http://www.gnu.org/licenses/>.
 *
 * Copyright 2009 (C) Sindre Mehus
 */
package net.sourceforge.subsonic.compat;

import java.util.Collections;
import java.util.HashMap;
import java.util.Map;
import java.util.Properties;

/**
 * Configuration for the compatibility edge layer routing decisions.
 * 
 * <p>This class manages per-endpoint routing configuration, determining whether
 * each REST API endpoint should be handled by the legacy controller or by an
 * extracted/modern handler.</p>
 * 
 * <h3>Configuration Format</h3>
 * <p>Route targets can be configured via Spring properties using the format:</p>
 * <pre>
 *   # Route-specific targeting (feature flag style)
 *   compat.route.getMusicFolders=LEGACY
 *   compat.route.ping=LEGACY
 *   compat.route.getLicense=LEGACY
 *   
 *   # Future: route to extracted handlers
 *   # compat.route.getMusicFolders=EXTRACTED
 * </pre>
 * 
 * <h3>Default Behavior</h3>
 * <p>All routes default to {@link RouteTarget#LEGACY} during the initial
 * pass-through phase. This ensures zero behavior change when the compatibility
 * edge layer is first introduced.</p>
 * 
 * <h3>Strangler Fig Pattern</h3>
 * <p>As endpoints are migrated to extracted handlers, their configuration can
 * be changed from LEGACY to EXTRACTED. This allows incremental modernization
 * without breaking external clients.</p>
 * 
 * @author Subsonic Team
 * @since 5.3
 * @see RouteTarget
 * @see CompatibilityEdge
 */
public class CompatibilityConfig {
    
    /**
     * Property prefix for route-specific targeting configuration.
     * Example: compat.route.getMusicFolders=LEGACY
     */
    public static final String PROP_ROUTE_PREFIX = "compat.route.";
    
    /**
     * Property for the default target when no route-specific config exists.
     * Default value: LEGACY
     */
    public static final String PROP_DEFAULT_TARGET = "compat.defaultTarget";
    
    private final Map<String, RouteTarget> routeTargets;
    private RouteTarget defaultTarget;
    
    /**
     * Creates a new configuration with all routes defaulting to LEGACY.
     */
    public CompatibilityConfig() {
        this.routeTargets = new HashMap<String, RouteTarget>();
        this.defaultTarget = RouteTarget.LEGACY;
    }
    
    /**
     * Creates a new configuration initialized from Spring properties.
     * 
     * @param properties Spring properties containing route configuration
     */
    public CompatibilityConfig(Properties properties) {
        this();
        if (properties != null) {
            loadFromProperties(properties);
        }
    }
    
    /**
     * Loads route configuration from properties.
     * 
     * <p>Recognized property formats:</p>
     * <ul>
     *   <li>{@code compat.defaultTarget=LEGACY|EXTRACTED} - default for all routes</li>
     *   <li>{@code compat.route.&lt;endpoint&gt;=LEGACY|EXTRACTED} - per-endpoint override</li>
     * </ul>
     * 
     * @param properties the properties to load from
     */
    public void loadFromProperties(Properties properties) {
        // Load default target
        String defaultTargetStr = properties.getProperty(PROP_DEFAULT_TARGET);
        if (defaultTargetStr != null) {
            this.defaultTarget = parseRouteTarget(defaultTargetStr, RouteTarget.LEGACY);
        }
        
        // Load route-specific targets
        for (String propName : properties.stringPropertyNames()) {
            if (propName.startsWith(PROP_ROUTE_PREFIX)) {
                String endpoint = propName.substring(PROP_ROUTE_PREFIX.length());
                String targetStr = properties.getProperty(propName);
                RouteTarget target = parseRouteTarget(targetStr, this.defaultTarget);
                routeTargets.put(endpoint, target);
            }
        }
    }
    
    /**
     * Gets the routing target for a specific endpoint.
     * 
     * @param endpoint the endpoint name (e.g., "getMusicFolders", "ping")
     * @return the routing target, defaults to LEGACY if not specifically configured
     */
    public RouteTarget getTarget(String endpoint) {
        RouteTarget target = routeTargets.get(endpoint);
        return target != null ? target : defaultTarget;
    }
    
    /**
     * Gets the default routing target for all unconfigured endpoints.
     * 
     * @return the default routing target
     */
    public RouteTarget getDefaultTarget() {
        return defaultTarget;
    }
    
    /**
     * Sets the default routing target for all unconfigured endpoints.
     * 
     * @param defaultTarget the default routing target
     */
    public void setDefaultTarget(RouteTarget defaultTarget) {
        this.defaultTarget = defaultTarget;
    }
    
    /**
     * Sets the routing target for a specific endpoint.
     * 
     * <p>This method is primarily useful for testing. Production configuration
     * should use properties-based configuration.</p>
     * 
     * @param endpoint the endpoint name (e.g., "getMusicFolders", "ping")
     * @param target the routing target
     */
    public void setTarget(String endpoint, RouteTarget target) {
        if (target == null) {
            routeTargets.remove(endpoint);
        } else {
            routeTargets.put(endpoint, target);
        }
    }
    
    /**
     * Returns an unmodifiable view of all configured route targets.
     * 
     * @return map of endpoint names to routing targets
     */
    public Map<String, RouteTarget> getAllConfiguredTargets() {
        return Collections.unmodifiableMap(routeTargets);
    }
    
    /**
     * Checks if any routes are configured to use EXTRACTED handlers.
     * 
     * <p>Useful for logging and monitoring the strangler fig migration progress.</p>
     * 
     * @return true if at least one route is configured for EXTRACTED
     */
    public boolean hasExtractedRoutes() {
        if (defaultTarget == RouteTarget.EXTRACTED) {
            return true;
        }
        for (RouteTarget target : routeTargets.values()) {
            if (target == RouteTarget.EXTRACTED) {
                return true;
            }
        }
        return false;
    }
    
    /**
     * Counts the number of endpoints configured for EXTRACTED handling.
     * 
     * @return count of EXTRACTED routes
     */
    public int getExtractedRouteCount() {
        int count = 0;
        for (RouteTarget target : routeTargets.values()) {
            if (target == RouteTarget.EXTRACTED) {
                count++;
            }
        }
        return count;
    }
    
    /**
     * Parses a string to a RouteTarget enum value.
     * 
     * @param value the string value to parse
     * @param fallback the fallback value if parsing fails
     * @return the parsed RouteTarget or the fallback
     */
    private RouteTarget parseRouteTarget(String value, RouteTarget fallback) {
        if (value == null) {
            return fallback;
        }
        try {
            return RouteTarget.valueOf(value.trim().toUpperCase());
        } catch (IllegalArgumentException e) {
            return fallback;
        }
    }
    
    @Override
    public String toString() {
        StringBuilder sb = new StringBuilder();
        sb.append("CompatibilityConfig[defaultTarget=").append(defaultTarget);
        if (!routeTargets.isEmpty()) {
            sb.append(", configuredRoutes=").append(routeTargets.size());
            sb.append(", extractedCount=").append(getExtractedRouteCount());
        }
        sb.append("]");
        return sb.toString();
    }
    
    // ============================================================
    // RoutingFlag Convenience Methods
    // ============================================================
    
    /**
     * Gets a RoutingFlag instance for this configuration.
     * 
     * <p>The RoutingFlag provides a convenient, rollback-friendly API
     * for controlling route targeting at runtime.</p>
     * 
     * @return a RoutingFlag instance for this config
     */
    public RoutingFlag getRoutingFlag() {
        return new RoutingFlag(this);
    }
    
    /**
     * Sets the routing target for an endpoint (alias for setTarget).
     * 
     * <p>This method provides an explicit API for runtime route control,
     * matching the terminology used in the task requirements.</p>
     * 
     * @param endpoint the endpoint name
     * @param target the route target (LEGACY or EXTRACTED)
     */
    public void setRouteTarget(String endpoint, RouteTarget target) {
        setTarget(endpoint, target);
    }
    
    /**
     * Gets the routing target for an endpoint (alias for getTarget).
     * 
     * <p>This method provides an explicit API for runtime route queries,
     * matching the terminology used in the task requirements.</p>
     * 
     * @param endpoint the endpoint name
     * @return the route target (LEGACY or EXTRACTED)
     */
    public RouteTarget getRouteTarget(String endpoint) {
        return getTarget(endpoint);
    }
}
}
