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

import junit.framework.TestCase;

/**
 * Automated verification test for the rollback procedure.
 * 
 * <p>This test verifies that the one-step rollback procedure correctly
 * restores legacy routing without requiring application restart.</p>
 * 
 * <h3>Rollback Procedure Being Verified</h3>
 * <pre>
 *   // One-step rollback:
 *   config.getRoutingFlag().rollback("endpointName");
 *   
 *   // Or via direct method:
 *   config.setRouteTarget("endpointName", RouteTarget.LEGACY);
 * </pre>
 * 
 * <h3>Test Scenarios</h3>
 * <ol>
 *   <li>Enable extracted route</li>
 *   <li>Verify route is EXTRACTED</li>
 *   <li>Execute rollback</li>
 *   <li>Verify route is LEGACY</li>
 *   <li>Verify rollback is immediate (no restart needed)</li>
 * </ol>
 * 
 * @author Subsonic Team
 * @since 5.3
 * @see RoutingFlag
 * @see CompatibilityConfig
 */
public class RollbackVerificationTest extends TestCase {
    
    private CompatibilityConfig config;
    private RoutingFlag routingFlag;
    
    /** Test endpoint name */
    private static final String TEST_ENDPOINT = "getMusicFolders";
    
    /**
     * Sets up the test environment.
     */
    @Override
    protected void setUp() throws Exception {
        super.setUp();
        config = new CompatibilityConfig();
        routingFlag = config.getRoutingFlag();
    }
    
    /**
     * Tears down the test environment.
     */
    @Override
    protected void tearDown() throws Exception {
        config = null;
        routingFlag = null;
        super.tearDown();
    }
    
    // ============================================================
    // Core Rollback Verification Tests
    // ============================================================
    
    /**
     * Verifies the complete rollback procedure.
     * 
     * <p>This is the primary test that validates the rollback procedure
     * works correctly:</p>
     * <ol>
     *   <li>Start with LEGACY routing</li>
     *   <li>Enable EXTRACTED routing</li>
     *   <li>Execute rollback</li>
     *   <li>Verify LEGACY routing is restored</li>
     * </ol>
     */
    public void testRollbackProcedureRestoresLegacyRoute() {
        // Step 1: Verify initial state is LEGACY
        assertEquals("Initial state should be LEGACY", 
            RouteTarget.LEGACY, config.getRouteTarget(TEST_ENDPOINT));
        assertTrue("Initial routing should be LEGACY", 
            routingFlag.isLegacy(TEST_ENDPOINT));
        
        // Step 2: Enable EXTRACTED routing
        routingFlag.enableExtracted(TEST_ENDPOINT);
        
        // Step 3: Verify EXTRACTED routing is active
        assertEquals("After enable, route should be EXTRACTED",
            RouteTarget.EXTRACTED, config.getRouteTarget(TEST_ENDPOINT));
        assertTrue("Should be EXTRACTED after enable",
            routingFlag.isExtracted(TEST_ENDPOINT));
        assertFalse("Should NOT be LEGACY after enable",
            routingFlag.isLegacy(TEST_ENDPOINT));
        
        // Step 4: Execute rollback (ONE-STEP OPERATION)
        routingFlag.rollback(TEST_ENDPOINT);
        
        // Step 5: Verify LEGACY routing is restored
        assertEquals("After rollback, route should be LEGACY",
            RouteTarget.LEGACY, config.getRouteTarget(TEST_ENDPOINT));
        assertTrue("Should be LEGACY after rollback",
            routingFlag.isLegacy(TEST_ENDPOINT));
        assertFalse("Should NOT be EXTRACTED after rollback",
            routingFlag.isExtracted(TEST_ENDPOINT));
    }
    
    /**
     * Verifies that rollback is immediate without restart.
     * 
     * <p>The key requirement is that rollback takes effect immediately.
     * This test verifies that subsequent route lookups return LEGACY
     * after rollback.</p>
     */
    public void testRollbackIsImmediateNoRestartRequired() {
        // Enable EXTRACTED
        routingFlag.enableExtracted(TEST_ENDPOINT);
        assertTrue("Should be EXTRACTED", routingFlag.isExtracted(TEST_ENDPOINT));
        
        // Execute rollback
        routingFlag.rollback(TEST_ENDPOINT);
        
        // Immediately verify - no restart, no delay, no refresh needed
        // The next call to getRouteTarget should return LEGACY
        RouteTarget immediate = config.getRouteTarget(TEST_ENDPOINT);
        assertEquals("Rollback should be immediate", RouteTarget.LEGACY, immediate);
        
        // Multiple verifications to ensure stability
        for (int i = 0; i < 5; i++) {
            assertEquals("Rollback should persist across calls",
                RouteTarget.LEGACY, config.getRouteTarget(TEST_ENDPOINT));
        }
    }
    
    /**
     * Verifies rollback via direct CompatibilityConfig method.
     */
    public void testRollbackViaConfigSetRouteTarget() {
        // Enable EXTRACTED using RoutingFlag
        routingFlag.enableExtracted(TEST_ENDPOINT);
        assertTrue(routingFlag.isExtracted(TEST_ENDPOINT));
        
        // Rollback via direct config method (alternative rollback path)
        config.setRouteTarget(TEST_ENDPOINT, RouteTarget.LEGACY);
        
        // Verify rollback
        assertTrue("Rollback via setRouteTarget should work",
            routingFlag.isLegacy(TEST_ENDPOINT));
    }
    
    /**
     * Verifies rollback via setTarget method.
     */
    public void testRollbackViaConfigSetTarget() {
        // Enable EXTRACTED
        config.setTarget(TEST_ENDPOINT, RouteTarget.EXTRACTED);
        assertTrue(routingFlag.isExtracted(TEST_ENDPOINT));
        
        // Rollback via setTarget
        config.setTarget(TEST_ENDPOINT, RouteTarget.LEGACY);
        
        // Verify
        assertTrue("Rollback via setTarget should work",
            routingFlag.isLegacy(TEST_ENDPOINT));
    }
    
    // ============================================================
    // Multi-Endpoint Rollback Tests
    // ============================================================
    
    /**
     * Verifies rollbackAll restores all endpoints to LEGACY.
     */
    public void testRollbackAllEndpoints() {
        String endpoint1 = "getMusicFolders";
        String endpoint2 = "ping";
        String endpoint3 = "getLicense";
        
        // Enable EXTRACTED for multiple endpoints
        routingFlag.enableExtracted(endpoint1);
        routingFlag.enableExtracted(endpoint2);
        routingFlag.enableExtracted(endpoint3);
        
        // Verify all are EXTRACTED
        assertTrue(routingFlag.isExtracted(endpoint1));
        assertTrue(routingFlag.isExtracted(endpoint2));
        assertTrue(routingFlag.isExtracted(endpoint3));
        assertEquals(3, routingFlag.getExtractedRouteCount());
        
        // Execute rollbackAll (ONE-STEP for all endpoints)
        routingFlag.rollbackAll();
        
        // Verify all are back to LEGACY
        assertTrue("All should be LEGACY after rollbackAll",
            routingFlag.isLegacy(endpoint1));
        assertTrue(routingFlag.isLegacy(endpoint2));
        assertTrue(routingFlag.isLegacy(endpoint3));
        assertEquals("No EXTRACTED routes after rollbackAll",
            0, routingFlag.getExtractedRouteCount());
    }
    
    /**
     * Verifies rollback of a single endpoint doesn't affect others.
     */
    public void testSelectiveRollbackDoesNotAffectOtherEndpoints() {
        String endpoint1 = "getMusicFolders";
        String endpoint2 = "ping";
        
        // Enable both endpoints
        routingFlag.enableExtracted(endpoint1);
        routingFlag.enableExtracted(endpoint2);
        
        // Rollback only endpoint1
        routingFlag.rollback(endpoint1);
        
        // Verify endpoint1 is LEGACY, endpoint2 is still EXTRACTED
        assertTrue("Rolled back endpoint should be LEGACY",
            routingFlag.isLegacy(endpoint1));
        assertTrue("Other endpoint should remain EXTRACTED",
            routingFlag.isExtracted(endpoint2));
    }
    
    // ============================================================
    // Edge Case Tests
    // ============================================================
    
    /**
     * Verifies rollback when already in LEGACY state (idempotent).
     */
    public void testRollbackWhenAlreadyLegacyIsSafe() {
        // Ensure LEGACY state
        routingFlag.enableLegacy(TEST_ENDPOINT);
        assertTrue(routingFlag.isLegacy(TEST_ENDPOINT));
        
        // Rollback again - should be safe (idempotent)
        routingFlag.rollback(TEST_ENDPOINT);
        
        // Still LEGACY
        assertTrue("Rollback when already LEGACY should be safe",
            routingFlag.isLegacy(TEST_ENDPOINT));
    }
    
    /**
     * Verifies multiple rollback calls are safe.
     */
    public void testMultipleRollbackCallsAreSafe() {
        // Enable EXTRACTED
        routingFlag.enableExtracted(TEST_ENDPOINT);
        
        // Multiple rollbacks
        routingFlag.rollback(TEST_ENDPOINT);
        routingFlag.rollback(TEST_ENDPOINT);
        routingFlag.rollback(TEST_ENDPOINT);
        
        // Should still be LEGACY
        assertTrue("Multiple rollbacks should be safe",
            routingFlag.isLegacy(TEST_ENDPOINT));
    }
    
    /**
     * Verifies reset removes the override, reverting to default.
     */
    public void testResetRemovesOverride() {
        // Set default to LEGACY
        config.setDefaultTarget(RouteTarget.LEGACY);
        
        // Enable EXTRACTED
        routingFlag.enableExtracted(TEST_ENDPOINT);
        assertTrue(routingFlag.isExtracted(TEST_ENDPOINT));
        
        // Reset removes the override
        routingFlag.reset(TEST_ENDPOINT);
        
        // Should revert to default (LEGACY)
        assertTrue("Reset should revert to default",
            routingFlag.isLegacy(TEST_ENDPOINT));
    }
    
    // ============================================================
    // RoutingFlag Factory Tests
    // ============================================================
    
    /**
     * Verifies RoutingFlag factory method.
     */
    public void testRoutingFlagFactoryMethod() {
        RoutingFlag flag = RoutingFlag.forConfig(config);
        assertNotNull("Factory method should create RoutingFlag", flag);
        assertSame("Factory should use provided config", config, flag.getConfig());
    }
    
    /**
     * Verifies RoutingFlag constructor rejects null config.
     */
    public void testRoutingFlagRejectsNullConfig() {
        try {
            new RoutingFlag(null);
            fail("Should throw IllegalArgumentException for null config");
        } catch (IllegalArgumentException expected) {
            // Expected
        }
    }
    
    // ============================================================
    // Round-Trip Tests
    // ============================================================
    
    /**
     * Verifies enable/rollback/enable/rollback round-trip.
     */
    public void testRoundTripEnableRollback() {
        // First cycle
        routingFlag.enableExtracted(TEST_ENDPOINT);
        assertTrue(routingFlag.isExtracted(TEST_ENDPOINT));
        routingFlag.rollback(TEST_ENDPOINT);
        assertTrue(routingFlag.isLegacy(TEST_ENDPOINT));
        
        // Second cycle
        routingFlag.enableExtracted(TEST_ENDPOINT);
        assertTrue(routingFlag.isExtracted(TEST_ENDPOINT));
        routingFlag.rollback(TEST_ENDPOINT);
        assertTrue(routingFlag.isLegacy(TEST_ENDPOINT));
        
        // Third cycle
        routingFlag.enableExtracted(TEST_ENDPOINT);
        assertTrue(routingFlag.isExtracted(TEST_ENDPOINT));
        routingFlag.rollback(TEST_ENDPOINT);
        assertTrue(routingFlag.isLegacy(TEST_ENDPOINT));
    }
}
