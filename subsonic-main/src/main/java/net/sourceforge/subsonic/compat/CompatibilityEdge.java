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

import java.lang.reflect.Method;
import java.util.HashMap;
import java.util.Map;
import java.util.Properties;


import javax.servlet.http.HttpServletRequest;
import javax.servlet.http.HttpServletResponse;

import net.sourceforge.subsonic.Logger;

import org.springframework.web.servlet.ModelAndView;
import org.springframework.web.servlet.mvc.multiaction.MultiActionController;

/**
 * Compatibility edge layer for the strangler fig pattern.
 * 
 * <p>This controller acts as a routing delegate between legacy handlers and
 * extracted/modern handlers. It determines which handler should process each
 * request based on the {@link CompatibilityConfig} configuration.</p>
 * 
 * <h3>Strangler Fig Pattern</h3>
 * <p>This class implements the strangler fig pattern for incrementally modernizing
 * the REST API. Requests are routed based on configuration:</p>
 * <ul>
 *   <li>{@link RouteTarget#LEGACY} - Delegate to the legacy RESTController</li>
 *   <li>{@link RouteTarget#EXTRACTED} - Delegate to extracted handlers (future)</li>
 * </ul>
 * 
 * <h3>Pass-Through Phase</h3>
 * <p>In the initial deployment, all routes are configured for LEGACY targeting,
 * making this layer completely transparent. The request and response are passed
 * through unchanged to the legacy handler.</p>
 * 
 * <h3>Future: Extracted Handlers</h3>
 * <p>As endpoints are extracted into focused handlers, they can be enabled via
 * configuration without code changes:</p>
 * <pre>
 *   compat.route.getMusicFolders=EXTRACTED
 * </pre>
 * 
 * @author Subsonic Team
 * @since 5.3
 * @see RouteTarget
 * @see CompatibilityConfig
 */
public class CompatibilityEdge extends MultiActionController {
    
    private static final Logger LOG = Logger.getLogger(CompatibilityEdge.class);
    
    /** The configuration for route targeting decisions */
    private CompatibilityConfig config;
    
    /** The legacy RESTController to delegate to for LEGACY routes */
    private Object legacyController;
    
    /** Map of extracted handlers (future: endpoint -> handler mapping) */
    private Map<String, Object> extractedHandlers;
    
    /**
     * Default constructor. Creates an edge layer with default configuration
     * (all routes to LEGACY).
     */
    public CompatibilityEdge() {
        this.config = new CompatibilityConfig();
        this.extractedHandlers = new HashMap<String, Object>();
    }
    
    /**
     * Creates an edge layer with the specified configuration.
     * 
     * @param config the compatibility configuration
     */
    public CompatibilityEdge(CompatibilityConfig config) {
        this.config = config != null ? config : new CompatibilityConfig();
        this.extractedHandlers = new HashMap<String, Object>();
    }
    
    /**
     * Creates an edge layer with configuration from properties.
     * 
     * @param properties Spring properties containing route configuration
     */
    public CompatibilityEdge(Properties properties) {
        this.config = new CompatibilityConfig(properties);
        this.extractedHandlers = new HashMap<String, Object>();
    }
    
    /**
     * Initializes the edge layer. Called by Spring after properties are set.
     */
    public void init() {
        LOG.info("CompatibilityEdge initialized: " + config.toString());
        if (config.hasExtractedRoutes()) {
            LOG.info("Routes configured for EXTRACTED handling: " + config.getExtractedRouteCount());
        }
    }
    
    /**
     * Main routing method. Determines the target and delegates accordingly.
     * 
     * <p>This method is called by Spring MVC for all endpoint invocations.
     * It determines the endpoint name from the method name being invoked,
     * looks up the routing target, and delegates to the appropriate handler.</p>
     * 
     * @param request the HTTP request
     * @param response the HTTP response
     * @return the ModelAndView from the delegated handler
     * @throws Exception if handler execution fails
     */
    protected ModelAndView routeRequest(HttpServletRequest request, HttpServletResponse response,
                                        String methodName, Object... args) throws Exception {
        RouteTarget target = config.getTarget(methodName);
        
        if (target == RouteTarget.EXTRACTED) {
            return routeToExtracted(methodName, request, response, args);
        } else {
            return routeToLegacy(methodName, request, response, args);
        }
    }
    
    /**
     * Routes the request to the legacy handler.
     * 
     * <p>This method uses reflection to invoke the same method on the legacy
     * controller, preserving the exact request/response semantics.</p>
     * 
     * @param methodName the endpoint method name
     * @param request the HTTP request
     * @param response the HTTP response
     * @param args additional arguments
     * @return the ModelAndView from the legacy handler
     * @throws Exception if legacy handler execution fails
     */
    protected ModelAndView routeToLegacy(String methodName, HttpServletRequest request,
                                         HttpServletResponse response, Object... args) throws Exception {
        if (legacyController == null) {
            throw new IllegalStateException("Legacy controller not configured");
        }
        
        // Use reflection to invoke the method on the legacy controller
        Method method = findMethod(legacyController.getClass(), methodName, 
                                   HttpServletRequest.class, HttpServletResponse.class);
        if (method == null) {
            throw new NoSuchMethodException(
                "Method not found on legacy controller: " + methodName);
        }
        
        return (ModelAndView) method.invoke(legacyController, request, response);
    }
    
    /**
     * Routes the request to an extracted handler.
     * 
     * <p>This method is a placeholder for future extracted handler routing.
     * Currently throws UnsupportedOperationException as no endpoints are
     * configured for EXTRACTED routing.</p>
     * 
     * @param methodName the endpoint method name
     * @param request the HTTP request
     * @param response the HTTP response
     * @param args additional arguments
     * @return the ModelAndView from the extracted handler
     * @throws Exception if extracted handler execution fails
     */
    protected ModelAndView routeToExtracted(String methodName, HttpServletRequest request,
                                            HttpServletResponse response, Object... args) throws Exception {
        Object handler = extractedHandlers.get(methodName);
        if (handler == null) {
            throw new IllegalStateException(
                "No extracted handler registered for: " + methodName);
        }
        
        // Find and invoke the method on the extracted handler
        Method method = findMethod(handler.getClass(), methodName, 
                                   HttpServletRequest.class, HttpServletResponse.class);
        if (method == null) {
            throw new NoSuchMethodException(
                "Method not found on extracted handler: " + methodName);
        }
        
        // Invoke the method - extracted handlers write directly to response
        method.invoke(handler, request, response);
        
        // Return null since extracted handlers write directly to response
        return null;
    }
    
    /**
     * Finds a method by name and parameter types on a class.
     * 
     * @param clazz the class to search
     * @param methodName the method name
     * @param paramTypes the parameter types
     * @return the Method or null if not found
     */
    private Method findMethod(Class<?> clazz, String methodName, Class<?>... paramTypes) {
        try {
            return clazz.getMethod(methodName, paramTypes);
        } catch (NoSuchMethodException e) {
            // Try declared methods (includes protected)
            for (Method method : clazz.getDeclaredMethods()) {
                if (method.getName().equals(methodName) && 
                    paramsMatch(method.getParameterTypes(), paramTypes)) {
                    method.setAccessible(true);
                    return method;
                }
            }
            return null;
        }
    }
    
    /**
     * Checks if parameter types match.
     */
    private boolean paramsMatch(Class<?>[] actual, Class<?>[] expected) {
        if (actual.length != expected.length) {
            return false;
        }
        for (int i = 0; i < actual.length; i++) {
            if (!actual[i].isAssignableFrom(expected[i])) {
                return false;
            }
        }
        return true;
    }
    
    // ============================================================
    // Endpoint Methods - All delegate to routeRequest
    // ============================================================
    
    /**
     * Handles the ping endpoint. Delegates based on configuration.
     */
    public ModelAndView ping(HttpServletRequest request, HttpServletResponse response) throws Exception {
        return routeRequest(request, response, "ping");
    }
    
    /**
     * Handles the getLicense endpoint. Delegates based on configuration.
     */
    public ModelAndView getLicense(HttpServletRequest request, HttpServletResponse response) throws Exception {
        return routeRequest(request, response, "getLicense");
    }
    
    /**
     * Handles the getMusicFolders endpoint. Delegates based on configuration.
     */
    public ModelAndView getMusicFolders(HttpServletRequest request, HttpServletResponse response) throws Exception {
        return routeRequest(request, response, "getMusicFolders");
    }
    
    /**
     * Handles the getIndexes endpoint. Delegates based on configuration.
     */
    public ModelAndView getIndexes(HttpServletRequest request, HttpServletResponse response) throws Exception {
        return routeRequest(request, response, "getIndexes");
    }
    
    /**
     * Handles the getMusicDirectory endpoint. Delegates based on configuration.
     */
    public ModelAndView getMusicDirectory(HttpServletRequest request, HttpServletResponse response) throws Exception {
        return routeRequest(request, response, "getMusicDirectory");
    }
    
    /**
     * Handles the getGenres endpoint. Delegates based on configuration.
     */
    public ModelAndView getGenres(HttpServletRequest request, HttpServletResponse response) throws Exception {
        return routeRequest(request, response, "getGenres");
    }
    
    /**
     * Handles the getArtists endpoint. Delegates based on configuration.
     */
    public ModelAndView getArtists(HttpServletRequest request, HttpServletResponse response) throws Exception {
        return routeRequest(request, response, "getArtists");
    }
    
    /**
     * Handles the getArtist endpoint. Delegates based on configuration.
     */
    public ModelAndView getArtist(HttpServletRequest request, HttpServletResponse response) throws Exception {
        return routeRequest(request, response, "getArtist");
    }
    
    /**
     * Handles the getAlbum endpoint. Delegates based on configuration.
     */
    public ModelAndView getAlbum(HttpServletRequest request, HttpServletResponse response) throws Exception {
        return routeRequest(request, response, "getAlbum");
    }
    
    /**
     * Handles the getSong endpoint. Delegates based on configuration.
     */
    public ModelAndView getSong(HttpServletRequest request, HttpServletResponse response) throws Exception {
        return routeRequest(request, response, "getSong");
    }
    
    /**
     * Handles the getVideos endpoint. Delegates based on configuration.
     */
    public ModelAndView getVideos(HttpServletRequest request, HttpServletResponse response) throws Exception {
        return routeRequest(request, response, "getVideos");
    }
    
    /**
     * Handles the getAlbumList endpoint. Delegates based on configuration.
     */
    public ModelAndView getAlbumList(HttpServletRequest request, HttpServletResponse response) throws Exception {
        return routeRequest(request, response, "getAlbumList");
    }
    
    /**
     * Handles the getAlbumList2 endpoint. Delegates based on configuration.
     */
    public ModelAndView getAlbumList2(HttpServletRequest request, HttpServletResponse response) throws Exception {
        return routeRequest(request, response, "getAlbumList2");
    }
    
    /**
     * Handles the getRandomSongs endpoint. Delegates based on configuration.
     */
    public ModelAndView getRandomSongs(HttpServletRequest request, HttpServletResponse response) throws Exception {
        return routeRequest(request, response, "getRandomSongs");
    }
    
    /**
     * Handles the getSongsByGenre endpoint. Delegates based on configuration.
     */
    public ModelAndView getSongsByGenre(HttpServletRequest request, HttpServletResponse response) throws Exception {
        return routeRequest(request, response, "getSongsByGenre");
    }
    
    /**
     * Handles the getNowPlaying endpoint. Delegates based on configuration.
     */
    public ModelAndView getNowPlaying(HttpServletRequest request, HttpServletResponse response) throws Exception {
        return routeRequest(request, response, "getNowPlaying");
    }
    
    /**
     * Handles the search endpoint. Delegates based on configuration.
     */
    public ModelAndView search(HttpServletRequest request, HttpServletResponse response) throws Exception {
        return routeRequest(request, response, "search");
    }
    
    /**
     * Handles the search2 endpoint. Delegates based on configuration.
     */
    public ModelAndView search2(HttpServletRequest request, HttpServletResponse response) throws Exception {
        return routeRequest(request, response, "search2");
    }
    
    /**
     * Handles the search3 endpoint. Delegates based on configuration.
     */
    public ModelAndView search3(HttpServletRequest request, HttpServletResponse response) throws Exception {
        return routeRequest(request, response, "search3");
    }
    
    /**
     * Handles the getPlaylists endpoint. Delegates based on configuration.
     */
    public ModelAndView getPlaylists(HttpServletRequest request, HttpServletResponse response) throws Exception {
        return routeRequest(request, response, "getPlaylists");
    }
    
    /**
     * Handles the getPlaylist endpoint. Delegates based on configuration.
     */
    public ModelAndView getPlaylist(HttpServletRequest request, HttpServletResponse response) throws Exception {
        return routeRequest(request, response, "getPlaylist");
    }
    
    /**
     * Handles the createPlaylist endpoint. Delegates based on configuration.
     */
    public ModelAndView createPlaylist(HttpServletRequest request, HttpServletResponse response) throws Exception {
        return routeRequest(request, response, "createPlaylist");
    }
    
    /**
     * Handles the updatePlaylist endpoint. Delegates based on configuration.
     */
    public ModelAndView updatePlaylist(HttpServletRequest request, HttpServletResponse response) throws Exception {
        return routeRequest(request, response, "updatePlaylist");
    }
    
    /**
     * Handles the deletePlaylist endpoint. Delegates based on configuration.
     */
    public ModelAndView deletePlaylist(HttpServletRequest request, HttpServletResponse response) throws Exception {
        return routeRequest(request, response, "deletePlaylist");
    }
    
    /**
     * Handles the stream endpoint. Delegates based on configuration.
     */
    public ModelAndView stream(HttpServletRequest request, HttpServletResponse response) throws Exception {
        return routeRequest(request, response, "stream");
    }
    
    /**
     * Handles the download endpoint. Delegates based on configuration.
     */
    public ModelAndView download(HttpServletRequest request, HttpServletResponse response) throws Exception {
        return routeRequest(request, response, "download");
    }
    
    /**
     * Handles the hls endpoint. Delegates based on configuration.
     */
    public ModelAndView hls(HttpServletRequest request, HttpServletResponse response) throws Exception {
        return routeRequest(request, response, "hls");
    }
    
    /**
     * Handles the getCoverArt endpoint. Delegates based on configuration.
     */
    public ModelAndView getCoverArt(HttpServletRequest request, HttpServletResponse response) throws Exception {
        return routeRequest(request, response, "getCoverArt");
    }
    
    /**
     * Handles the getAvatar endpoint. Delegates based on configuration.
     */
    public ModelAndView getAvatar(HttpServletRequest request, HttpServletResponse response) throws Exception {
        return routeRequest(request, response, "getAvatar");
    }
    
    /**
     * Handles the star endpoint. Delegates based on configuration.
     */
    public ModelAndView star(HttpServletRequest request, HttpServletResponse response) throws Exception {
        return routeRequest(request, response, "star");
    }
    
    /**
     * Handles the unstar endpoint. Delegates based on configuration.
     */
    public ModelAndView unstar(HttpServletRequest request, HttpServletResponse response) throws Exception {
        return routeRequest(request, response, "unstar");
    }
    
    /**
     * Handles the getStarred endpoint. Delegates based on configuration.
     */
    public ModelAndView getStarred(HttpServletRequest request, HttpServletResponse response) throws Exception {
        return routeRequest(request, response, "getStarred");
    }
    
    /**
     * Handles the getStarred2 endpoint. Delegates based on configuration.
     */
    public ModelAndView getStarred2(HttpServletRequest request, HttpServletResponse response) throws Exception {
        return routeRequest(request, response, "getStarred2");
    }
    
    /**
     * Handles the setRating endpoint. Delegates based on configuration.
     */
    public ModelAndView setRating(HttpServletRequest request, HttpServletResponse response) throws Exception {
        return routeRequest(request, response, "setRating");
    }
    
    /**
     * Handles the getLyrics endpoint. Delegates based on configuration.
     */
    public ModelAndView getLyrics(HttpServletRequest request, HttpServletResponse response) throws Exception {
        return routeRequest(request, response, "getLyrics");
    }
    
    /**
     * Handles the getArtistInfo endpoint. Delegates based on configuration.
     */
    public ModelAndView getArtistInfo(HttpServletRequest request, HttpServletResponse response) throws Exception {
        return routeRequest(request, response, "getArtistInfo");
    }
    
    /**
     * Handles the getArtistInfo2 endpoint. Delegates based on configuration.
     */
    public ModelAndView getArtistInfo2(HttpServletRequest request, HttpServletResponse response) throws Exception {
        return routeRequest(request, response, "getArtistInfo2");
    }
    
    /**
     * Handles the getSimilarSongs endpoint. Delegates based on configuration.
     */
    public ModelAndView getSimilarSongs(HttpServletRequest request, HttpServletResponse response) throws Exception {
        return routeRequest(request, response, "getSimilarSongs");
    }
    
    /**
     * Handles the getSimilarSongs2 endpoint. Delegates based on configuration.
     */
    public ModelAndView getSimilarSongs2(HttpServletRequest request, HttpServletResponse response) throws Exception {
        return routeRequest(request, response, "getSimilarSongs2");
    }
    
    /**
     * Handles the getTopSongs endpoint. Delegates based on configuration.
     */
    public ModelAndView getTopSongs(HttpServletRequest request, HttpServletResponse response) throws Exception {
        return routeRequest(request, response, "getTopSongs");
    }
    
    // ============================================================
    // Spring Property Setters
    // ============================================================
    
    /**
     * Sets the compatibility configuration.
     * 
     * @param config the configuration
     */
    public void setConfig(CompatibilityConfig config) {
        this.config = config;
    }
    
    /**
     * Gets the compatibility configuration.
     * 
     * @return the configuration
     */
    public CompatibilityConfig getConfig() {
        return config;
    }
    
    /**
     * Sets the legacy controller to delegate to.
     * 
     * @param legacyController the legacy RESTController
     */
    public void setLegacyController(Object legacyController) {
        this.legacyController = legacyController;
    }
    
    /**
     * Gets the legacy controller.
     * 
     * @return the legacy controller
     */
    public Object getLegacyController() {
        return legacyController;
    }
    
    /**
     * Registers an extracted handler for an endpoint.
     * 
     * @param endpoint the endpoint name
     * @param handler the extracted handler
     */
    public void registerExtractedHandler(String endpoint, Object handler) {
        extractedHandlers.put(endpoint, handler);
    }
    
    public void unregisterExtractedHandler(String endpoint) {
        extractedHandlers.remove(endpoint);
    }
    
    /**
     * Sets all extracted handlers at once (for Spring property injection).
     * 
     * <p>This method allows Spring to inject a map of endpoint names to handlers,
     * which is more convenient than registering each handler individually.</p>
     * 
     * @param handlers map of endpoint names to extracted handlers
     */
    public void setExtractedHandlers(Map<String, Object> handlers) {
        if (handlers != null) {
            this.extractedHandlers.putAll(handlers);
        }
    }
}
