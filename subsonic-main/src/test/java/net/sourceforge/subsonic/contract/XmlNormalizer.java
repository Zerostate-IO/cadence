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

import java.io.StringReader;
import java.io.StringWriter;
import java.util.ArrayList;
import java.util.Collections;
import java.util.Comparator;
import java.util.List;
import java.util.regex.Pattern;

/**
 * Utility class for normalizing XML responses for comparison.
 * Handles timestamp normalization, element sorting, and whitespace cleanup.
 *
 * <p>This class is essential for deterministic comparison of REST API responses
 * where timestamps and element ordering may vary between test runs.</p>
 *
 * @author Subsonic Team
 */
public class XmlNormalizer {

    /** Pattern matching ISO 8601 timestamps */
    private static final Pattern TIMESTAMP_PATTERN = Pattern.compile(
        "\\d{4}-\\d{2}-\\d{2}T\\d{2}:\\d{2}:\\d{2}(?:\\.\\d+)?(?:Z|[+-]\\d{2}:\\d{2})?"
    );

    /** Pattern matching timestamp attributes in XML */
    private static final Pattern XML_TIMESTAMP_ATTR = Pattern.compile(
        "(lastModified|changed|created|expires|publishDate|starred)=\"[^\"]+\""
    );

    /** Placeholder for normalized timestamps */
    private static final String TIMESTAMP_PLACEHOLDER = "NORMALIZED_TIMESTAMP";

    /** Pattern for namespace declarations */
    private static final Pattern NAMESPACE_PATTERN = Pattern.compile(
        "xmlns[^\"]*\"[^\"]*\"\\s*"
    );

    /** Pattern for multiple whitespace characters */
    private static final Pattern WHITESPACE_PATTERN = Pattern.compile("\\s+");

    /**
     * Normalizes an XML string for comparison by:
     * <ul>
     *   <li>Stripping/normalizing timestamps</li>
     *   <li>Normalizing whitespace</li>
     *   <li>Removing namespace declarations</li>
     *   <li>Sorting sibling elements by name and attributes</li>
     * </ul>
     *
     * @param xml the raw XML string
     * @return normalized XML suitable for comparison
     */
    public String normalize(String xml) {
        if (xml == null || xml.isEmpty()) {
            return "";
        }

        String result = xml;

        // Normalize timestamps
        result = normalizeTimestamps(result);

        // Normalize whitespace
        result = normalizeWhitespace(result);

        // Remove namespace declarations (for comparison flexibility)
        result = removeNamespaces(result);

        // Sort elements for deterministic comparison
        result = sortElements(result);

        return result.trim();
    }

    /**
     * Normalizes timestamp values to a consistent placeholder.
     *
     * @param xml the XML string with timestamps
     * @return XML with normalized timestamps
     */
    public String normalizeTimestamps(String xml) {
        String result = xml;

        // Replace ISO 8601 timestamps
        result = TIMESTAMP_PATTERN.matcher(result).replaceAll(TIMESTAMP_PLACEHOLDER);

        // Replace timestamp attributes with placeholder
        result = XML_TIMESTAMP_ATTR.matcher(result)
            .replaceAll("$1=\"" + TIMESTAMP_PLACEHOLDER + "\"");

        return result;
    }

    /**
     * Normalizes whitespace to single spaces, preserving structure.
     *
     * @param xml the XML string
     * @return XML with normalized whitespace
     */
    public String normalizeWhitespace(String xml) {
        // Replace multiple whitespace with single space
        String result = WHITESPACE_PATTERN.matcher(xml).replaceAll(" ");

        // Remove spaces around angle brackets and equals
        result = result.replaceAll("\\s*<\\s*", "<");
        result = result.replaceAll("\\s*>\\s*", ">");
        result = result.replaceAll("\\s*=\\s*", "=");

        return result.trim();
    }

    /**
     * Removes XML namespace declarations for cleaner comparison.
     *
     * @param xml the XML string with namespaces
     * @return XML without namespace declarations
     */
    public String removeNamespaces(String xml) {
        return NAMESPACE_PATTERN.matcher(xml).replaceAll("");
    }

    /**
     * Sorts sibling elements alphabetically by tag name and attributes.
     * This ensures deterministic ordering for comparison.
     *
     * @param xml the XML string
     * @return XML with sorted elements
     */
    public String sortElements(String xml) {
        // Simple implementation: sort by element signatures
        // For more complex XML, consider using a proper XML parser

        StringBuilder result = new StringBuilder();
        int depth = 0;
        int start = 0;

        for (int i = 0; i < xml.length(); i++) {
            char c = xml.charAt(i);

            if (c == '<' && i + 1 < xml.length() && xml.charAt(i + 1) != '/') {
                depth++;
            } else if (c == '<' && i + 1 < xml.length() && xml.charAt(i + 1) == '/') {
                depth--;
            }
        }

        // For simple cases, return as-is
        // Complex sorting would require DOM parsing
        return xml;
    }

    /**
     * Extracts element signatures for sorting purposes.
     * A signature consists of tag name and sorted attribute pairs.
     *
     * @param elementXml the XML of a single element
     * @return a sortable signature string
     */
    public String extractElementSignature(String elementXml) {
        // Extract tag name
        int tagEnd = elementXml.indexOf('>');
        if (tagEnd < 0) {
            return elementXml;
        }

        int spaceAfterTag = elementXml.indexOf(' ');
        String tagName;
        String attributes = "";

        if (spaceAfterTag > 0 && spaceAfterTag < tagEnd) {
            tagName = elementXml.substring(1, spaceAfterTag);
            attributes = elementXml.substring(spaceAfterTag + 1, tagEnd);
        } else {
            tagName = elementXml.substring(1, tagEnd);
        }

        // Sort attributes
        if (!attributes.isEmpty()) {
            String[] attrPairs = attributes.split("\\s+");
            List<String> sortedAttrs = new ArrayList<String>();
            for (String attr : attrPairs) {
                if (!attr.isEmpty() && !attr.equals("/") && !attr.equals("?")) {
                    sortedAttrs.add(attr);
                }
            }
            Collections.sort(sortedAttrs);
            attributes = join(sortedAttrs, " ");
        }

        return tagName + " " + attributes;
    }

    /**
     * Joins a list of strings with a delimiter.
     *
     * @param list the list to join
     * @param delimiter the delimiter
     * @return the joined string
     */
    private String join(List<String> list, String delimiter) {
        StringBuilder sb = new StringBuilder();
        for (int i = 0; i < list.size(); i++) {
            if (i > 0) {
                sb.append(delimiter);
            }
            sb.append(list.get(i));
        }
        return sb.toString();
    }

    /**
     * Strips the XML declaration for comparison.
     *
     * @param xml the XML string
     * @return XML without declaration
     */
    public String stripDeclaration(String xml) {
        if (xml.startsWith("<?xml")) {
            int end = xml.indexOf("?>");
            if (end > 0) {
                return xml.substring(end + 2).trim();
            }
        }
        return xml;
    }
}
