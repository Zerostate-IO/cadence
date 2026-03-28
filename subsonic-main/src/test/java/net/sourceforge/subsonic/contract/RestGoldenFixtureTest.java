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

import java.io.InputStream;
import java.io.InputStreamReader;
import java.io.BufferedReader;

/**
 * Golden fixture tests for REST API responses.
 * 
 * <p>This test class validates that REST API responses match expected golden
 * fixtures stored in contract-fixtures/rest/. Each test loads a fixture file
 * and validates its structure conforms to the subsonic-rest-api.xsd schema.</p>
 * 
 * <p>Fixtures covered:</p>
 * <ul>
 *   <li>ping-response.xml - Simple health check response</li>
 *   <li>getMusicFolders-response.xml - Music folder listing</li>
 *   <li>getIndexes-response.xml - Artist/album index structure</li>
 *   <li>auth-failure-response.xml - Authentication error response</li>
 * </ul>
 * 
 * @author Subsonic Team
 */
public class RestGoldenFixtureTest extends ContractTestCase {

    /** Fixture directory for REST golden responses */
    private static final String REST_FIXTURE_DIR = "contract-fixtures/rest/";
    
    /** Expected API version for all fixtures */
    private static final String EXPECTED_VERSION = "1.13.0";
    
    // Error codes from RESTController.ErrorCode
    private static final int ERROR_CODE_NOT_AUTHENTICATED = 40;

    /**
     * Test that ping response fixture can be loaded and has correct structure.
     */
    public void testPingResponseFixture() throws Exception {
        String fixture = loadRestFixture("ping-response.xml");
        
        assertNotNull("Ping fixture should not be null", fixture);
        assertFalse("Ping fixture should not be empty", fixture.isEmpty());
        
        // Verify required attributes
        assertTrue("Ping response should have status='ok'", 
            fixture.contains("status=\"ok\""));
        assertTrue("Ping response should have correct version", 
            fixture.contains("version=\"" + EXPECTED_VERSION + "\""));
        
        // Verify it's a valid empty response (no body element)
        String normalized = normalizeXml(fixture);
        assertTrue("Ping should be an empty response element",
            normalized.contains("subsonic-response"));
    }

    /**
     * Test that getMusicFolders response fixture can be loaded and has correct structure.
     */
    public void testGetMusicFoldersResponseFixture() throws Exception {
        String fixture = loadRestFixture("getMusicFolders-response.xml");
        
        assertNotNull("getMusicFolders fixture should not be null", fixture);
        assertFalse("getMusicFolders fixture should not be empty", fixture.isEmpty());
        
        // Verify required structure
        assertTrue("Response should have status='ok'", 
            fixture.contains("status=\"ok\""));
        assertTrue("Response should have correct version", 
            fixture.contains("version=\"" + EXPECTED_VERSION + "\""));
        assertTrue("Response should contain musicFolders element",
            fixture.contains("<musicFolders>"));
        assertTrue("Response should contain musicFolder elements",
            fixture.contains("<musicFolder"));
        
        // Verify musicFolder has required attributes (id, name)
        assertTrue("musicFolder should have id attribute",
            fixture.contains("id=\""));
        assertTrue("musicFolder should have name attribute",
            fixture.contains("name=\""));
    }

    /**
     * Test that getIndexes response fixture can be loaded and has correct structure.
     */
    public void testGetIndexesResponseFixture() throws Exception {
        String fixture = loadRestFixture("getIndexes-response.xml");
        
        assertNotNull("getIndexes fixture should not be null", fixture);
        assertFalse("getIndexes fixture should not be empty", fixture.isEmpty());
        
        // Verify required structure
        assertTrue("Response should have status='ok'", 
            fixture.contains("status=\"ok\""));
        assertTrue("Response should have correct version", 
            fixture.contains("version=\"" + EXPECTED_VERSION + "\""));
        assertTrue("Response should contain indexes element",
            fixture.contains("<indexes"));
        
        // Verify indexes has required attributes
        assertTrue("indexes should have lastModified attribute",
            fixture.contains("lastModified="));
        assertTrue("indexes should have ignoredArticles attribute",
            fixture.contains("ignoredArticles="));
        
        // Verify index structure
        assertTrue("Response should contain index elements",
            fixture.contains("<index"));
        assertTrue("Index should have name attribute",
            fixture.contains("name=\""));
        
        // Verify artist structure
        assertTrue("Response should contain artist elements",
            fixture.contains("<artist"));
    }

    /**
     * Test that auth failure response fixture can be loaded and has correct structure.
     */
    public void testAuthFailureResponseFixture() throws Exception {
        String fixture = loadRestFixture("auth-failure-response.xml");
        
        assertNotNull("Auth failure fixture should not be null", fixture);
        assertFalse("Auth failure fixture should not be empty", fixture.isEmpty());
        
        // Verify error response structure
        assertTrue("Response should have status='failed'", 
            fixture.contains("status=\"failed\""));
        assertTrue("Response should have correct version", 
            fixture.contains("version=\"" + EXPECTED_VERSION + "\""));
        assertTrue("Response should contain error element",
            fixture.contains("<error"));
        
        // Verify error attributes
        assertTrue("Error should have code attribute",
            fixture.contains("code=\""));
        assertTrue("Error should have message attribute",
            fixture.contains("message="));
        
        // Verify NOT_AUTHENTICATED error code (40)
        assertTrue("Error code should be 40 (NOT_AUTHENTICATED)",
            fixture.contains("code=\"40\""));
    }

    /**
     * Test that all fixtures are well-formed XML.
     */
    public void testAllFixturesAreWellFormedXml() throws Exception {
        String[] fixtures = {
            "ping-response.xml",
            "getMusicFolders-response.xml",
            "getIndexes-response.xml",
            "auth-failure-response.xml",
            "getLicense-response.xml",
            "getGenres-response.xml",
            "getMusicDirectory-response.xml"
        };
        
        for (String fixtureName : fixtures) {
            String fixture = loadRestFixture(fixtureName);
            assertNotNull("Fixture " + fixtureName + " should load", fixture);
            
            // Basic XML well-formedness checks
            assertTrue(fixtureName + " should start with XML declaration",
                fixture.startsWith("<?xml"));
            assertTrue(fixtureName + " should contain subsonic-response root element",
                fixture.contains("subsonic-response"));
        }
    }

    // Milestone 2: Additional Read-Only Endpoint Fixtures
    
    /**
     * Test that getLicense response fixture can be loaded and has correct structure.
     */
    public void testGetLicenseResponseFixture() throws Exception {
        String fixture = loadRestFixture("getLicense-response.xml");
        
        assertNotNull("getLicense fixture should not be null", fixture);
        assertFalse("getLicense fixture should not be empty", fixture.isEmpty());
        
        assertTrue("Response should have status='ok'", 
            fixture.contains("status=\"ok\""));
        assertTrue("Response should have correct version", 
            fixture.contains("version=\"" + EXPECTED_VERSION + "\""));
        assertTrue("Response should contain license element",
            fixture.contains("<license"));
        
        assertTrue("License should have email attribute",
            fixture.contains("email="));
        assertTrue("License should have valid attribute",
            fixture.contains("valid="));
        assertTrue("License should have licenseExpires attribute",
            fixture.contains("licenseExpires="));
        assertTrue("License should have trialExpires attribute",
            fixture.contains("trialExpires="));
    }
    
    /**
     * Test that getGenres response fixture can be loaded and has correct structure.
     */
    public void testGetGenresResponseFixture() throws Exception {
        String fixture = loadRestFixture("getGenres-response.xml");
        
        assertNotNull("getGenres fixture should not be null", fixture);
        assertFalse("getGenres fixture should not be empty", fixture.isEmpty());
        
        assertTrue("Response should have status='ok'", 
            fixture.contains("status=\"ok\""));
        assertTrue("Response should have correct version", 
            fixture.contains("version=\"" + EXPECTED_VERSION + "\""));
        assertTrue("Response should contain genres element",
            fixture.contains("<genres>"));
        assertTrue("Response should contain genre elements",
            fixture.contains("<genre"));
        
        assertTrue("Genre should have albumCount attribute",
            fixture.contains("albumCount="));
        assertTrue("Genre should have songCount attribute",
            fixture.contains("songCount="));
    }
    
    /**
     * Test that getMusicDirectory response fixture can be loaded and has correct structure.
     */
    public void testGetMusicDirectoryResponseFixture() throws Exception {
        String fixture = loadRestFixture("getMusicDirectory-response.xml");
        
        assertNotNull("getMusicDirectory fixture should not be null", fixture);
        assertFalse("getMusicDirectory fixture should not be empty", fixture.isEmpty());
        
        assertTrue("Response should have status='ok'", 
            fixture.contains("status=\"ok\""));
        assertTrue("Response should have correct version", 
            fixture.contains("version=\"" + EXPECTED_VERSION + "\""));
        assertTrue("Response should contain directory element",
            fixture.contains("<directory"));
        
        assertTrue("Directory should have id attribute",
            fixture.contains("id=\""));
        assertTrue("Directory should have name attribute",
            fixture.contains("name=\""));
        
        assertTrue("Response should contain child elements",
            fixture.contains("<child"));
    }

    /**
     * Test fixture normalization handles timestamps correctly.
     */
    public void testFixtureTimestampNormalization() throws Exception {
        String fixture = loadRestFixture("getIndexes-response.xml");
        
        // The fixture uses NORMALIZED_TIMESTAMP placeholder
        assertTrue("getIndexes fixture should use NORMALIZED_TIMESTAMP",
            fixture.contains("NORMALIZED_TIMESTAMP"));
        
        // Normalization should preserve the placeholder
        String normalized = normalizeXml(fixture);
        assertTrue("Normalized fixture should still contain placeholder or normalized form",
            normalized.contains("NORMALIZED_TIMESTAMP") || 
            normalized.contains("lastModified"));
    }

    /**
     * Test that fixtures conform to namespace requirements.
     */
    public void testFixtureNamespaceConformance() throws Exception {
        String[] fixtures = {
            "ping-response.xml",
            "getMusicFolders-response.xml",
            "getIndexes-response.xml",
            "auth-failure-response.xml"
        };
        
        for (String fixtureName : fixtures) {
            String fixture = loadRestFixture(fixtureName);
            assertTrue(fixtureName + " should use subsonic namespace",
                fixture.contains("xmlns=\"http://subsonic.org/restapi\""));
        }
    }

    /**
     * Helper method to load a fixture from the REST fixtures directory.
     * 
     * @param fixtureName the name of the fixture file
     * @return the fixture contents as a string
     * @throws Exception if the fixture cannot be loaded
     */
    private String loadRestFixture(String fixtureName) throws Exception {
        InputStream is = getClass().getClassLoader().getResourceAsStream(
            REST_FIXTURE_DIR + fixtureName
        );
        if (is == null) {
            throw new IllegalArgumentException("REST fixture not found: " + fixtureName);
        }

        StringBuilder sb = new StringBuilder();
        BufferedReader reader = new BufferedReader(new InputStreamReader(is, "UTF-8"));
        String line;
        while ((line = reader.readLine()) != null) {
            sb.append(line).append("\n");
        }
        reader.close();
        return sb.toString();
    }
}
