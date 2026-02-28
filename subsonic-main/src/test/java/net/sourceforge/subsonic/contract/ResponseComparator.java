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

import java.util.ArrayList;
import java.util.List;

/**
 * Utility class for comparing REST API responses.
 * Supports both XML and JSON format comparisons.
 *
 * <p>This class provides comparison utilities for golden response testing,
 * allowing flexible comparison of API responses with tolerance for
 * non-deterministic fields like timestamps.</p>
 *
 * @author Subsonic Team
 */
public class ResponseComparator {

    private final XmlNormalizer xmlNormalizer;

    /** Fields that should be ignored during comparison */
    private final List<String> ignoredFields;

    /** Fields that should have timestamp normalization applied */
    private final List<String> timestampFields;

    public ResponseComparator() {
        this.xmlNormalizer = new XmlNormalizer();
        this.ignoredFields = new ArrayList<String>();
        this.timestampFields = new ArrayList<String>();

        // Default timestamp fields from the Subsonic API schema
        addTimestampField("lastModified");
        addTimestampField("changed");
        addTimestampField("created");
        addTimestampField("expires");
        addTimestampField("publishDate");
        addTimestampField("starred");
        addTimestampField("licenseExpires");
        addTimestampField("trialExpires");
        addTimestampField("lastVisited");
    }

    /**
     * Adds a field to be ignored during comparison.
     *
     * @param fieldName the field name to ignore
     */
    public void addIgnoredField(String fieldName) {
        if (!ignoredFields.contains(fieldName)) {
            ignoredFields.add(fieldName);
        }
    }

    /**
     * Adds a field to be treated as a timestamp (normalized before comparison).
     *
     * @param fieldName the field name to normalize as timestamp
     */
    public void addTimestampField(String fieldName) {
        if (!timestampFields.contains(fieldName)) {
            timestampFields.add(fieldName);
        }
    }

    /**
     * Compares two XML responses for equivalence.
     *
     * @param expected the expected XML response
     * @param actual the actual XML response
     * @return a ComparisonResult indicating match status and any differences
     */
    public ComparisonResult compareXml(String expected, String actual) {
        String normalizedExpected = xmlNormalizer.normalize(expected);
        String normalizedActual = xmlNormalizer.normalize(actual);

        if (normalizedExpected.equals(normalizedActual)) {
            return ComparisonResult.match();
        }

        return ComparisonResult.mismatch(
            "XML responses do not match",
            findDifferences(normalizedExpected, normalizedActual)
        );
    }

    /**
     * Compares two JSON responses for equivalence.
     *
     * @param expected the expected JSON response
     * @param actual the actual JSON response
     * @return a ComparisonResult indicating match status and any differences
     */
    public ComparisonResult compareJson(String expected, String actual) {
        // Normalize JSON (basic implementation)
        String normalizedExpected = normalizeJson(expected);
        String normalizedActual = normalizeJson(actual);

        if (normalizedExpected.equals(normalizedActual)) {
            return ComparisonResult.match();
        }

        return ComparisonResult.mismatch(
            "JSON responses do not match",
            findDifferences(normalizedExpected, normalizedActual)
        );
    }

    /**
     * Normalizes a JSON string for comparison.
     *
     * @param json the JSON string
     * @return normalized JSON
     */
    private String normalizeJson(String json) {
        if (json == null || json.isEmpty()) {
            return "";
        }

        String result = json;

        // Remove whitespace
        result = result.replaceAll("\\s+", " ").trim();

        // Normalize timestamps in JSON values
        for (String field : timestampFields) {
            // Match "field": "timestamp" or "field": timestamp
            result = result.replaceAll(
                "\"" + field + "\"\\s*:\\s*\"[^\"]+\"",
                "\"" + field + "\":\"NORMALIZED_TIMESTAMP\""
            );
            result = result.replaceAll(
                "\"" + field + "\"\\s*:\\s*\\d+",
                "\"" + field + "\":\"NORMALIZED_TIMESTAMP\""
            );
        }

        return result;
    }

    /**
     * Finds differences between two strings.
     *
     * @param expected the expected string
     * @param actual the actual string
     * @return a list of difference descriptions
     */
    private List<String> findDifferences(String expected, String actual) {
        List<String> differences = new ArrayList<String>();

        // Simple line-by-line comparison
        String[] expectedLines = expected.split("\n");
        String[] actualLines = actual.split("\n");

        int maxLines = Math.max(expectedLines.length, actualLines.length);
        for (int i = 0; i < maxLines; i++) {
            String expectedLine = i < expectedLines.length ? expectedLines[i] : "";
            String actualLine = i < actualLines.length ? actualLines[i] : "";

            if (!expectedLine.equals(actualLine)) {
                differences.add(String.format(
                    "Line %d: expected '%s', got '%s'",
                    i + 1,
                    truncate(expectedLine, 100),
                    truncate(actualLine, 100)
                ));
            }
        }

        return differences;
    }

    /**
     * Truncates a string to a maximum length.
     *
     * @param s the string to truncate
     * @param maxLength the maximum length
     * @return the truncated string
     */
    private String truncate(String s, int maxLength) {
        if (s == null) {
            return "";
        }
        if (s.length() <= maxLength) {
            return s;
        }
        return s.substring(0, maxLength - 3) + "...";
    }

    /**
     * Result of a comparison operation.
     */
    public static class ComparisonResult {
        private final boolean matches;
        private final String message;
        private final List<String> differences;

        private ComparisonResult(boolean matches, String message, List<String> differences) {
            this.matches = matches;
            this.message = message;
            this.differences = differences;
        }

        public static ComparisonResult match() {
            return new ComparisonResult(true, "Responses match", new ArrayList<String>());
        }

        public static ComparisonResult mismatch(String message, List<String> differences) {
            return new ComparisonResult(false, message, differences);
        }

        public boolean matches() {
            return matches;
        }

        public String getMessage() {
            return message;
        }

        public List<String> getDifferences() {
            return differences;
        }

        @Override
        public String toString() {
            if (matches) {
                return "MATCH";
            }
            StringBuilder sb = new StringBuilder();
            sb.append("MISMATCH: ").append(message);
            for (String diff : differences) {
                sb.append("\n  - ").append(diff);
            }
            return sb.toString();
        }
    }
}
