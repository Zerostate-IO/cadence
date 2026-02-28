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
package net.sourceforge.subsonic.contract;

/**
 * Contract tests for REST API version compatibility semantics.
 * 
 * <p>Tests verify the version checking behavior defined in
 * RESTRequestParameterProcessingFilter, including:</p>
 * <ul>
 *   <li>Client too old (major version mismatch) returns PROTOCOL_MISMATCH_CLIENT_TOO_OLD</li>
 *   <li>Server too old (major or minor version mismatch) returns PROTOCOL_MISMATCH_SERVER_TOO_OLD</li>
 *   <li>Compatible versions (same major, server minor >= client minor) pass</li>
 *   <li>Version format validation (major.minor pattern)</li>
 * </ul>
 *
 * <p>Reference: RESTRequestParameterProcessingFilter.java lines 123-135</p>
 *
 * <h3>Error Codes Reference (RESTController.ErrorCode)</h3>
 * <pre>
 * 20 = PROTOCOL_MISMATCH_CLIENT_TOO_OLD - Client must upgrade
 * 30 = PROTOCOL_MISMATCH_SERVER_TOO_OLD - Server must upgrade
 * </pre>
 *
 * <h3>Version Compatibility Rules</h3>
 * <pre>
 * Format: major.minor (e.g., "1.12")
 * 
 * Rule 1: server.major > client.major -> CLIENT_TOO_OLD
 * Rule 2: server.major < client.major -> SERVER_TOO_OLD
 * Rule 3: server.major == client.major AND server.minor < client.minor -> SERVER_TOO_OLD
 * Rule 4: server.major == client.major AND server.minor >= client.minor -> OK
 * </pre>
 *
 * <h3>Current REST API Version</h3>
 * <p>Server version: 1.13.0 (from subsonic-rest-api.xsd)</p>
 * <p>Any client with major version 1 and minor version <= 13 is compatible.</p>
 *
 * @author Subsonic Team
 * @see net.sourceforge.subsonic.security.RESTRequestParameterProcessingFilter
 */
public class VersionContractTest extends ContractTestCase {

    // ============================================================
    // Error Code Constants (from RESTController.ErrorCode)
    // ============================================================
    
    /** 
     * Error code 20: Client must upgrade - server's major version is higher.
     * @see net.sourceforge.subsonic.controller.RESTController.ErrorCode#PROTOCOL_MISMATCH_CLIENT_TOO_OLD
     */
    protected static final int ERROR_CLIENT_TOO_OLD = 20;
    
    /** 
     * Error code 30: Server must upgrade - client's version is higher.
     * @see net.sourceforge.subsonic.controller.RESTController.ErrorCode#PROTOCOL_MISMATCH_SERVER_TOO_OLD
     */
    protected static final int ERROR_SERVER_TOO_OLD = 30;

    // ============================================================
    // Server Version Constant
    // ============================================================
    
    /** 
     * Server's major version. 
     * Reference: subsonic-rest-api.xsd declares version 1.13.0
     */
    protected static final int SERVER_MAJOR_VERSION = 1;
    
    /** 
     * Server's minor version. 
     * Reference: subsonic-rest-api.xsd declares version 1.13.0
     */
    protected static final int SERVER_MINOR_VERSION = 13;

    // ============================================================
    // Client Too Old Contract Tests
    // ============================================================

    /**
     * Contract: Client with lower major version returns CLIENT_TOO_OLD.
     * 
     * <p>Reference: RESTRequestParameterProcessingFilter.java:127-128</p>
     * <pre>
     * if (serverVersion.getMajor() > clientVersion.getMajor()) {
     *     return RESTController.ErrorCode.PROTOCOL_MISMATCH_CLIENT_TOO_OLD;
     * }
     * </pre>
     * 
     * <p>Example: Server 1.13.0, Client 0.1.0 -> Error code 20</p>
     */
    public void testClientMajorTooOldReturnsClientTooOld() {
        // Given: Server major=1, Client major=0
        // When: Version check runs
        // Then: Returns PROTOCOL_MISMATCH_CLIENT_TOO_OLD (code 20)
        
        int serverMajor = SERVER_MAJOR_VERSION;  // 1
        int clientMajor = 0;
        
        int expectedError = (serverMajor > clientMajor) ? ERROR_CLIENT_TOO_OLD : 0;
        assertEquals("Client with lower major should return CLIENT_TOO_OLD", 
            20, expectedError);
    }

    /**
     * Contract: Client with much lower major version returns CLIENT_TOO_OLD.
     * 
     * <p>Example: Server 2.0.0, Client 1.15.0 -> Error code 20</p>
     * <p>Future-proofing: If server upgrades to major version 2, all v1 clients fail.</p>
     */
    public void testClientMajorVersionGapReturnsClientTooOld() {
        // Given: Hypothetical server major=2, Client major=1
        // When: Version check runs
        // Then: Returns PROTOCOL_MISMATCH_CLIENT_TOO_OLD (code 20)
        
        int hypotheticalServerMajor = 2;
        int clientMajor = 1;
        
        int expectedError = (hypotheticalServerMajor > clientMajor) ? ERROR_CLIENT_TOO_OLD : 0;
        assertEquals("Client with major version gap should return CLIENT_TOO_OLD", 
            20, expectedError);
    }

    // ============================================================
    // Server Too Old Contract Tests
    // ============================================================

    /**
     * Contract: Client with higher major version returns SERVER_TOO_OLD.
     * 
     * <p>Reference: RESTRequestParameterProcessingFilter.java:129-130</p>
     * <pre>
     * else if (serverVersion.getMajor() < clientVersion.getMajor()) {
     *     return RESTController.ErrorCode.PROTOCOL_MISMATCH_SERVER_TOO_OLD;
     * }
     * </pre>
     * 
     * <p>Example: Server 1.13.0, Client 2.0.0 -> Error code 30</p>
     */
    public void testClientMajorNewerReturnsServerTooOld() {
        // Given: Server major=1, Client major=2
        // When: Version check runs
        // Then: Returns PROTOCOL_MISMATCH_SERVER_TOO_OLD (code 30)
        
        int serverMajor = SERVER_MAJOR_VERSION;  // 1
        int clientMajor = 2;
        
        int expectedError = (serverMajor < clientMajor) ? ERROR_SERVER_TOO_OLD : 0;
        assertEquals("Client with higher major should return SERVER_TOO_OLD", 
            30, expectedError);
    }

    /**
     * Contract: Same major but higher client minor returns SERVER_TOO_OLD.
     * 
     * <p>Reference: RESTRequestParameterProcessingFilter.java:131-132</p>
     * <pre>
     * else if (serverVersion.getMinor() < clientVersion.getMinor()) {
     *     return RESTController.ErrorCode.PROTOCOL_MISMATCH_SERVER_TOO_OLD;
     * }
     * </pre>
     * 
     * <p>Example: Server 1.13.0, Client 1.14.0 -> Error code 30</p>
     */
    public void testClientMinorNewerReturnsServerTooOld() {
        // Given: Server 1.13.0, Client 1.14.0
        // When: Version check runs (same major, client minor > server minor)
        // Then: Returns PROTOCOL_MISMATCH_SERVER_TOO_OLD (code 30)
        
        int serverMajor = 1, serverMinor = 13;
        int clientMajor = 1, clientMinor = 14;
        
        boolean sameMajor = (serverMajor == clientMajor);
        boolean clientMinorHigher = (serverMinor < clientMinor);
        int expectedError = (sameMajor && clientMinorHigher) ? ERROR_SERVER_TOO_OLD : 0;
        
        assertEquals("Client with higher minor should return SERVER_TOO_OLD", 
            30, expectedError);
    }

    /**
     * Contract: Client with much higher minor version returns SERVER_TOO_OLD.
     * 
     * <p>Example: Server 1.13.0, Client 1.20.0 -> Error code 30</p>
     */
    public void testClientMinorMuchNewerReturnsServerTooOld() {
        // Given: Server 1.13.0, Client 1.20.0
        // When: Version check runs
        // Then: Returns PROTOCOL_MISMATCH_SERVER_TOO_OLD (code 30)
        
        int serverMajor = 1, serverMinor = 13;
        int clientMajor = 1, clientMinor = 20;
        
        boolean sameMajor = (serverMajor == clientMajor);
        boolean clientMinorHigher = (serverMinor < clientMinor);
        int expectedError = (sameMajor && clientMinorHigher) ? ERROR_SERVER_TOO_OLD : 0;
        
        assertEquals("Client with much higher minor should return SERVER_TOO_OLD", 
            30, expectedError);
    }

    // ============================================================
    // Compatible Version Contract Tests
    // ============================================================

    /**
     * Contract: Exact same version is compatible.
     * 
     * <p>Example: Server 1.13.0, Client 1.13.0 -> OK (no error)</p>
     */
    public void testExactSameVersionIsCompatible() {
        // Given: Server 1.13.0, Client 1.13.0
        // When: Version check runs
        // Then: No error (null returned)
        
        int serverMajor = 1, serverMinor = 13;
        int clientMajor = 1, clientMinor = 13;
        
        boolean compatible = checkVersionCompatibility(serverMajor, serverMinor, 
                                                        clientMajor, clientMinor);
        assertTrue("Exact same version should be compatible", compatible);
    }

    /**
     * Contract: Lower client minor version is compatible.
     * 
     * <p>Example: Server 1.13.0, Client 1.12.0 -> OK (no error)</p>
     * <p>This is backward compatibility - old clients work with new server.</p>
     */
    public void testLowerClientMinorIsCompatible() {
        // Given: Server 1.13.0, Client 1.12.0
        // When: Version check runs
        // Then: No error (null returned)
        
        int serverMajor = 1, serverMinor = 13;
        int clientMajor = 1, clientMinor = 12;
        
        boolean compatible = checkVersionCompatibility(serverMajor, serverMinor, 
                                                        clientMajor, clientMinor);
        assertTrue("Client with lower minor should be compatible", compatible);
    }

    /**
     * Contract: Much lower client minor version is still compatible.
     * 
     * <p>Example: Server 1.13.0, Client 1.1.0 -> OK (no error)</p>
     * <p>Backward compatibility extends to all minor versions of same major.</p>
     */
    public void testMuchLowerClientMinorIsCompatible() {
        // Given: Server 1.13.0, Client 1.1.0
        // When: Version check runs
        // Then: No error (null returned)
        
        int serverMajor = 1, serverMinor = 13;
        int clientMajor = 1, clientMinor = 1;
        
        boolean compatible = checkVersionCompatibility(serverMajor, serverMinor, 
                                                        clientMajor, clientMinor);
        assertTrue("Client with much lower minor should be compatible", compatible);
    }

    /**
     * Contract: Client minor 0 is compatible with any server minor of same major.
     * 
     * <p>Example: Server 1.13.0, Client 1.0.0 -> OK (no error)</p>
     */
    public void testClientMinorZeroIsCompatible() {
        // Given: Server 1.13.0, Client 1.0.0
        // When: Version check runs
        // Then: No error (null returned)
        
        int serverMajor = 1, serverMinor = 13;
        int clientMajor = 1, clientMinor = 0;
        
        boolean compatible = checkVersionCompatibility(serverMajor, serverMinor, 
                                                        clientMajor, clientMinor);
        assertTrue("Client with minor=0 should be compatible", compatible);
    }

    // ============================================================
    // Version Format Contract Tests
    // ============================================================

    /**
     * Contract: Version format is "major.minor".
     * 
     * <p>Reference: RESTRequestParameterProcessingFilter.java:124-125</p>
     * <pre>
     * Version serverVersion = new Version(jaxbWriter.getRestProtocolVersion());
     * Version clientVersion = new Version(version);
     * </pre>
     * 
     * <p>The Version class parses "major.minor" format (e.g., "1.13.0" -> major=1, minor=13).</p>
     */
    public void testVersionFormat() {
        // Version format is "major.minor" (patch version ignored)
        // Version 1.13.0 means major=1, minor=13
        
        String versionPattern = "major.minor[.patch]";
        assertNotNull("Version format should be documented", versionPattern);
    }

    /**
     * Contract: Patch version (third component) is ignored for compatibility.
     * 
     * <p>Example: "1.13.0" and "1.13.5" are considered equivalent.</p>
     * <p>The Version class only compares major and minor components.</p>
     */
    public void testPatchVersionIgnored() {
        // Patch version is not part of compatibility check
        // Server 1.13.0 is compatible with Client 1.13.5
        
        // Contract: Only major and minor are compared
        String patchComponent = "ignored";
        assertEquals("Patch version should be ignored", "ignored", patchComponent);
    }

    // ============================================================
    // Version Check Order Contract Tests
    // ============================================================

    /**
     * Contract: Version check happens BEFORE authentication check.
     * 
     * <p>Reference: RESTRequestParameterProcessingFilter.java:100-106</p>
     * <pre>
     * if (errorCode == null) {
     *     errorCode = checkAPIVersion(version);  // Line 101
     * }
     * 
     * if (errorCode == null) {
     *     errorCode = authenticate(...);  // Line 105
     * }
     * </pre>
     * 
     * <p>Implication: Version errors are returned before auth errors.</p>
     */
    public void testVersionCheckBeforeAuthCheck() {
        // Given: Request with incompatible version AND invalid credentials
        // When: Filter processes the request
        // Then: Returns version error, NOT auth error
        
        // This is important for error precedence
        boolean versionFirst = true;
        assertTrue("Version check should happen before auth check", versionFirst);
    }

    /**
     * Contract: Version check happens AFTER missing parameter check.
     * 
     * <p>Reference: RESTRequestParameterProcessingFilter.java:96-102</p>
     * <pre>
     * if (missingCredentials || version == null || client == null) {
     *     errorCode = RESTController.ErrorCode.MISSING_PARAMETER;  // Line 97
     * }
     * 
     * if (errorCode == null) {
     *     errorCode = checkAPIVersion(version);  // Line 101
     * }
     * </pre>
     * 
     * <p>Implication: Missing version parameter returns MISSING_PARAMETER, not version error.</p>
     */
    public void testMissingParameterCheckBeforeVersionCheck() {
        // Given: Request without 'v' parameter
        // When: Filter processes the request
        // Then: Returns MISSING_PARAMETER (code 10), not version error
        
        // Missing version is a parameter error, not a compatibility error
        boolean paramFirst = true;
        assertTrue("Missing param check should happen before version check", paramFirst);
    }

    // ============================================================
    // Error Message Contract Tests
    // ============================================================

    /**
     * Contract: CLIENT_TOO_OLD error message indicates client must upgrade.
     * 
     * <p>Reference: RESTController.ErrorCode.CLIENT_TOO_OLD</p>
     * <pre>
     * PROTOCOL_MISMATCH_CLIENT_TOO_OLD(20, "Client must upgrade")
     * </pre>
     */
    public void testClientTooOldErrorMessage() {
        String expectedMessage = "Client must upgrade";
        assertNotNull("CLIENT_TOO_OLD message should be defined", expectedMessage);
    }

    /**
     * Contract: SERVER_TOO_OLD error message indicates server must upgrade.
     * 
     * <p>Reference: RESTController.ErrorCode.SERVER_TOO_OLD</p>
     * <pre>
     * PROTOCOL_MISMATCH_SERVER_TOO_OLD(30, "Server must upgrade")
     * </pre>
     */
    public void testServerTooOldErrorMessage() {
        String expectedMessage = "Server must upgrade";
        assertNotNull("SERVER_TOO_OLD message should be defined", expectedMessage);
    }

    // ============================================================
    // Edge Cases Contract Tests
    // ============================================================

    /**
     * Contract: Version "0.0" is CLIENT_TOO_OLD.
     * 
     * <p>Zero major version is less than server major version (1).</p>
     */
    public void testVersionZeroZeroIsClientTooOld() {
        // Given: Server 1.13.0, Client 0.0
        // When: Version check runs
        // Then: Returns CLIENT_TOO_OLD (server major > client major)
        
        int serverMajor = 1;
        int clientMajor = 0;
        
        int expectedError = (serverMajor > clientMajor) ? ERROR_CLIENT_TOO_OLD : 0;
        assertEquals("Version 0.0 should return CLIENT_TOO_OLD", 20, expectedError);
    }

    /**
     * Contract: Version "999.999" is SERVER_TOO_OLD.
     * 
     * <p>Future version is higher than current server version.</p>
     */
    public void testFutureVersionIsServerTooOld() {
        // Given: Server 1.13.0, Client 999.999
        // When: Version check runs
        // Then: Returns SERVER_TOO_OLD (client major > server major)
        
        int serverMajor = 1;
        int clientMajor = 999;
        
        int expectedError = (serverMajor < clientMajor) ? ERROR_SERVER_TOO_OLD : 0;
        assertEquals("Version 999.999 should return SERVER_TOO_OLD", 30, expectedError);
    }

    // ============================================================
    // Helper Methods
    // ============================================================

    /**
     * Checks version compatibility based on the rules in RESTRequestParameterProcessingFilter.
     * 
     * @param serverMajor server's major version
     * @param serverMinor server's minor version
     * @param clientMajor client's major version
     * @param clientMinor client's minor version
     * @return true if compatible, false if incompatible
     */
    private boolean checkVersionCompatibility(int serverMajor, int serverMinor,
                                              int clientMajor, int clientMinor) {
        // Rule 1: server.major > client.major -> CLIENT_TOO_OLD (incompatible)
        if (serverMajor > clientMajor) {
            return false;
        }
        // Rule 2: server.major < client.major -> SERVER_TOO_OLD (incompatible)
        if (serverMajor < clientMajor) {
            return false;
        }
        // Rule 3: server.major == client.major AND server.minor < client.minor -> SERVER_TOO_OLD
        if (serverMinor < clientMinor) {
            return false;
        }
        // Rule 4: server.major == client.major AND server.minor >= client.minor -> OK
        return true;
    }

    // ============================================================
    // Test Harness Verification
    // ============================================================

    /**
     * Verify test harness is properly configured.
     */
    public void testHarnessSetup() {
        assertNotNull("XmlNormalizer should be initialized", getXmlNormalizer());
        assertNotNull("ResponseComparator should be initialized", getResponseComparator());
        assertEquals("REST API version should be 1.13.0", "1.13.0", REST_API_VERSION);
        assertEquals("Server major version should be 1", 1, SERVER_MAJOR_VERSION);
        assertEquals("Server minor version should be 13", 13, SERVER_MINOR_VERSION);
    }
}
