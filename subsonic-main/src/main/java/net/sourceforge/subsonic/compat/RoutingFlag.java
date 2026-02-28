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

/**
 * Feature flag class for explicit routing control in the compatibility edge layer.
 * 
 * <p>This class provides a type-safe, explicit mechanism for controlling route
 * targeting without requiring property file changes. It wraps the underlying
 * {@link CompatibilityConfig} to provide clear, rollback-friendly operations.</p>
 * 
 * <h3>Usage</h3>
 * <pre>
 *   // Get the routing flag instance from CompatibilityConfig
 *   RoutingFlag flag = config.getRoutingFlag();
 *   
 *   // Enable extracted route
 *   flag.enableExtracted("getMusicFolders");
 *   
 *   // Check current target
 *   if (flag.isExtracted("getMusicFolders")) {
 *       // ...
 *   }
 *   
 *   // Rollback to legacy
 *   flag.rollback("getMusicFolders");
 * </pre>
 * 
 * <h3>Rollback Procedure</h3>
 * <p>Rollback is a single method call that immediately restores the legacy
 * route target. No application restart is required:</p>
 * <pre>
 *   config.getRoutingFlag().rollback(endpointName);
 * </pre>
 * 
 * <h3>Thread Safety</h3>
 * <p>This class is NOT thread-safe. If concurrent access is required,
 * external synchronization must be provided. In typical Spring 2.5.6
 * deployments, requests are single-threaded per session.</p>
 * 
 * @author Subsonic Team
 * @since 5.3
 * @see CompatibilityConfig
 * @see RouteTarget
 */
public class RoutingFlag {
    
    private final CompatibilityConfig config;
    
    /**
     * Creates a new RoutingFlag that controls the given configuration.
     * 
     * @param config the compatibility configuration to control
     * @throws IllegalArgumentException if config is null
     */
    public RoutingFlag(CompatibilityConfig config) {
        if (config == null) {
            throw new IllegalArgumentException("Config cannot be null");
        }
        this.config = config;
    }
    
    /**
     * Gets the underlying configuration.
     * 
     * @return the compatibility configuration
     */
    public CompatibilityConfig getConfig() {
        return config;
    }
    
    // ============================================================
    // Route Target Control Methods
    // ============================================================
    
    /**
     * Enables the EXTRACTED route for the specified endpoint.
     * 
     * <p>After calling this method, requests to the endpoint will be
     * routed to the extracted handler instead of the legacy controller.</p>
     * 
     * @param endpoint the endpoint name (e.g., "getMusicFolders")
     */
    public void enableExtracted(String endpoint) {
        config.setTarget(endpoint, RouteTarget.EXTRACTED);
    }
    
    /**
     * Enables the LEGACY route for the specified endpoint.
     * 
     * <p>After calling this method, requests to the endpoint will be
     * routed to the legacy controller.</p>
     * 
     * @param endpoint the endpoint name (e.g., "getMusicFolders")
     */
    public void enableLegacy(String endpoint) {
        config.setTarget(endpoint, RouteTarget.LEGACY);
    }
    
    /**
     * Rolls back the endpoint to LEGACY routing.
     * 
     * <p>This is the primary rollback method. It immediately switches
     * the endpoint back to the legacy handler. No restart required.</p>
     * 
     * <h4>Rollback Procedure</h4>
     * <ol>
     *   <li>Call this method with the endpoint name</li>
     *   <li>Subsequent requests go to legacy handler</li>
     *   <li>Optional: verify with {@link #isLegacy(String)}</li>
     * </ol>
     * 
     * @param endpoint the endpoint name to rollback
     */
    public void rollback(String endpoint) {
        config.setTarget(endpoint, RouteTarget.LEGACY);
    }
    
    /**
     * Rolls back all endpoints to LEGACY routing.
     * 
     * <p>This is the nuclear rollback option that restores all routes
     * to their default LEGACY state.</p>
     */
    public void rollbackAll() {
        config.setDefaultTarget(RouteTarget.LEGACY);
        // Clear all per-endpoint overrides
        for (String endpoint : config.getAllConfiguredTargets().keySet()) {
            config.setTarget(endpoint, RouteTarget.LEGACY);
        }
    }
    
    /**
     * Removes the routing override for an endpoint, reverting to default.
     * 
     * @param endpoint the endpoint name
     */
    public void reset(String endpoint) {
        config.setTarget(endpoint, null);
    }
    
    // ============================================================
    // Query Methods
    // ============================================================
    
    /**
     * Checks if an endpoint is configured for EXTRACTED routing.
     * 
     * @param endpoint the endpoint name
     * @return true if the endpoint routes to EXTRACTED handler
     */
    public boolean isExtracted(String endpoint) {
        return config.getTarget(endpoint) == RouteTarget.EXTRACTED;
    }
    
    /**
     * Checks if an endpoint is configured for LEGACY routing.
     * 
     * @param endpoint the endpoint name
     * @return true if the endpoint routes to LEGACY handler
     */
    public boolean isLegacy(String endpoint) {
        return config.getTarget(endpoint) == RouteTarget.LEGACY;
    }
    
    /**
     * Gets the current route target for an endpoint.
     * 
     * @param endpoint the endpoint name
     * @return the current RouteTarget (LEGACY or EXTRACTED)
     */
    public RouteTarget getRouteTarget(String endpoint) {
        return config.getTarget(endpoint);
    }
    
    /**
     * Checks if any endpoints are configured for EXTRACTED routing.
     * 
     * @return true if at least one endpoint uses EXTRACTED
     */
    public boolean hasAnyExtractedRoutes() {
        return config.hasExtractedRoutes();
    }
    
    /**
     * Gets the count of endpoints configured for EXTRACTED routing.
     * 
     * @return the number of EXTRACTED routes
     */
    public int getExtractedRouteCount() {
        return config.getExtractedRouteCount();
    }
    
    // ============================================================
    // Convenience Factory Methods
    // ============================================================
    
    /**
     * Creates a RoutingFlag for the given configuration.
     * 
     * @param config the compatibility configuration
     * @return a new RoutingFlag instance
     */
    public static RoutingFlag forConfig(CompatibilityConfig config) {
        return new RoutingFlag(config);
    }
    
    @Override
    public String toString() {
        return "RoutingFlag[config=" + config + "]";
    }
}
