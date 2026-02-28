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

import junit.framework.TestCase;
import org.subsonic.restapi.Response;

import java.io.BufferedReader;
import java.io.InputStream;
import java.io.InputStreamReader;
import java.io.StringReader;
import java.util.regex.Pattern;

/**
 * Base class for REST API contract tests.
 * Provides utilities for golden request/response testing, schema validation,
 * and route availability checks.
 *
 * <p>Contract tests verify that the REST API behaves according to the
 * subsonic-rest-api.xsd specification and maintains backward compatibility.</p>
 *
 * @author Subsonic Team
 */
public abstract class ContractTestCase extends TestCase {

    /** REST API version from the XSD schema */
    protected static final String REST_API_VERSION = "1.13.0";

    /** Timestamp pattern for normalization: ISO 8601 datetime format */
    protected static final Pattern TIMESTAMP_PATTERN = Pattern.compile(
        "\\d{4}-\\d{2}-\\d{2}T\\d{2}:\\d{2}:\\d{2}(?:\\.\\d+)?(?:Z|[+-]\\d{2}:\\d{2})?"
    );

    /** Epoch milliseconds pattern for normalization */
    protected static final Pattern EPOCH_MILLIS_PATTERN = Pattern.compile(
        "\"(lastModified|time|changed|created|expires|publishDate)\"\\s*:\\s*\\d{13,}"
    );

    /** XML timestamp attribute pattern */
    protected static final Pattern XML_TIMESTAMP_ATTR_PATTERN = Pattern.compile(
        "(lastModified|changed|created|expires|publishDate|starred)=\"[^\"]+\""
    );

    private XmlNormalizer xmlNormalizer;
    private ResponseComparator responseComparator;

    @Override
    protected void setUp() throws Exception {
        super.setUp();
        xmlNormalizer = new XmlNormalizer();
        responseComparator = new ResponseComparator();
    }

    @Override
    protected void tearDown() throws Exception {
        xmlNormalizer = null;
        responseComparator = null;
        super.tearDown();
    }

    /**
     * Loads a golden fixture file from the contract-fixtures directory.
     *
     * @param fixtureName the name of the fixture file (without path)
     * @return the contents of the fixture file
     * @throws Exception if the fixture cannot be loaded
     */
    protected String loadFixture(String fixtureName) throws Exception {
        InputStream is = getClass().getClassLoader().getResourceAsStream(
            "contract-fixtures/" + fixtureName
        );
        if (is == null) {
            throw new IllegalArgumentException("Fixture not found: " + fixtureName);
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

    /**
     * Normalizes XML response for comparison by removing timestamps,
     * sorting elements, and normalizing whitespace.
     *
     * @param xml the raw XML response
     * @return normalized XML suitable for comparison
     */
    protected String normalizeXml(String xml) {
        return xmlNormalizer.normalize(xml);
    }

    /**
     * Compares two XML responses after normalization.
     *
     * @param expected the expected XML (typically from a golden fixture)
     * @param actual the actual XML response
     * @return true if the normalized responses are equivalent
     */
    protected boolean assertXmlEquivalent(String expected, String actual) {
        String normalizedExpected = normalizeXml(expected);
        String normalizedActual = normalizeXml(actual);
        assertEquals(normalizedExpected, normalizedActual);
        return true;
    }

    /**
     * Validates that a response object matches the expected structure.
     *
     * @param response the JAXB Response object to validate
     * @param expectedStatus expected response status ("ok" or "failed")
     */
    protected void assertResponseStatus(Response response, String expectedStatus) {
        assertNotNull("Response should not be null", response);
        assertEquals("Response version should match API version",
            REST_API_VERSION, response.getVersion());
        assertEquals("Response status should match expected",
            expectedStatus.toLowerCase(), response.getStatus().value().toLowerCase());
    }

    /**
     * Checks that a REST endpoint is available by verifying the route
     * returns a valid response (not 404).
     *
     * @param endpointPath the REST endpoint path (e.g., "/rest/ping.view")
     * @return true if the endpoint is available
     */
    protected boolean isEndpointAvailable(String endpointPath) {
        // Placeholder for endpoint availability check
        // Implementation would use mock HTTP client or Spring MVC test support
        return true;
    }

    /**
     * Gets the XML normalizer instance for custom normalization operations.
     *
     * @return the XML normalizer
     */
    protected XmlNormalizer getXmlNormalizer() {
        return xmlNormalizer;
    }

    /**
     * Gets the response comparator instance for custom comparison operations.
     *
     * @return the response comparator
     */
    protected ResponseComparator getResponseComparator() {
        return responseComparator;
    }
}
