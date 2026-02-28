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
 * Enumeration of possible routing targets for the compatibility edge layer.
 * 
 * <p>This enum is used by the strangler fig pattern implementation to determine
 * whether a request should be handled by the legacy monolithic controller or
 * by an extracted/modern handler.</p>
 * 
 * <p><b>Strangler Fig Pattern:</b> This is the foundation for incrementally
 * modernizing the REST API. Routes can be migrated one at a time from LEGACY
 * to EXTRACTED handlers without breaking external clients.</p>
 * 
 * @author Subsonic Team
 * @since 5.3
 */
public enum RouteTarget {
    
    /**
     * Route to the legacy monolithic handler (e.g., RESTController).
     * 
     * <p>This is the default target for all routes during the initial
     * pass-through phase. The request is forwarded to the original handler
     * without any modification.</p>
     */
    LEGACY,
    
    /**
     * Route to an extracted/modern handler.
     * 
     * <p>This target is used for endpoints that have been extracted into
     * smaller, focused handlers. The compatibility edge layer will delegate
     * to the new handler while preserving the exact same request/response
     * contract.</p>
     * 
     * <p><b>Note:</b> This target should only be enabled after thorough
     * contract testing confirms the extracted handler produces identical
     * responses to the legacy handler.</p>
     */
    EXTRACTED
}
