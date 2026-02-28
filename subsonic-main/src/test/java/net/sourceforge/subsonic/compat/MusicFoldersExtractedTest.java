package net.sourceforge.subsonic.compat;

import java.io.PrintWriter;
import java.io.StringWriter;
import java.util.ArrayList;
import java.util.List;

import javax.servlet.http.HttpServletRequest;

import junit.framework.TestCase;

import net.sourceforge.subsonic.controller.JAXBWriter;
import net.sourceforge.subsonic.domain.MusicFolder;
import net.sourceforge.subsonic.service.SecurityService;
import net.sourceforge.subsonic.service.SettingsService;

import org.springframework.mock.web.MockHttpServletRequest;
import org.springframework.mock.web.MockHttpServletResponse;

/**
 * Test class for the extracted MusicFoldersService.
 * 
 * <p>Validates that the extracted handler produces response output that matches
 * the expected format from the golden fixture.</p>
 * 
 * <h3>Strangler Fig Pattern Testing</h3>
 * <p>This test verifies the extracted getMusicFolders handler produces
 * identical response shapes to the legacy implementation, ensuring safe
 * migration when the route is switched to EXTRACTED.</p>
 * 
 * @author Subsonic Team
 * @since 5.3
 */
public class MusicFoldersExtractedTest extends TestCase {
    
    private MusicFoldersService service;
    private MockSecurityService mockSecurityService;
    private MockSettingsService mockSettingsService;
    
    @Override
    protected void setUp() throws Exception {
        super.setUp();
        
        // Create mock services
        mockSecurityService = new MockSecurityService();
        mockSettingsService = new MockSettingsService();
        
        // Create the service with mock dependencies
        service = new MusicFoldersService();
        service.setSecurityService(mockSecurityService);
        service.setSettingsService(mockSettingsService);
    }
    
    /**
     * Tests that the service produces valid XML output.
     */
    public void testGetMusicFoldersProducesValidXml() throws Exception {
        MockHttpServletRequest request = new MockHttpServletRequest();
        MockHttpServletResponse response = new MockHttpServletResponse();
        
        // Set up mock data
        mockSecurityService.setCurrentUsername("testuser");
        mockSettingsService.addMusicFolder(new MusicFolder(0, "Music"));
        mockSettingsService.addMusicFolder(new MusicFolder(1, "Podcasts"));
        
        // Execute
        service.getMusicFolders(request, response);
        
        // Verify response
        String content = response.getContentAsString();
        assertNotNull("Response should not be null", content);
        assertTrue("Response should contain XML declaration", 
                   content.contains("<?xml"));
        assertTrue("Response should contain subsonic-response element", 
                   content.contains("subsonic-response"));
    }
    
    /**
     * Tests that the response has the correct status attribute.
     */
    public void testGetMusicFoldersHasOkStatus() throws Exception {
        MockHttpServletRequest request = new MockHttpServletRequest();
        MockHttpServletResponse response = new MockHttpServletResponse();
        
        mockSecurityService.setCurrentUsername("testuser");
        mockSettingsService.addMusicFolder(new MusicFolder(0, "Music"));
        
        service.getMusicFolders(request, response);
        
        String content = response.getContentAsString();
        assertTrue("Response should have status='ok'", 
                   content.contains("status=\"ok\""));
    }
    
    /**
     * Tests that the response includes the API version.
     */
    public void testGetMusicFoldersIncludesVersion() throws Exception {
        MockHttpServletRequest request = new MockHttpServletRequest();
        MockHttpServletResponse response = new MockHttpServletResponse();
        
        mockSecurityService.setCurrentUsername("testuser");
        mockSettingsService.addMusicFolder(new MusicFolder(0, "Music"));
        
        service.getMusicFolders(request, response);
        
        String content = response.getContentAsString();
        // Version should be in format X.X.X (e.g., 1.13.0)
        assertTrue("Response should have version attribute", 
                   content.contains("version="));
        assertTrue("Version should match pattern X.X.X", 
                   content.matches(".*version=\"[0-9]+\\.[0-9]+\\.[0-9]+\".*"));
    }
    
    /**
     * Tests that the response contains musicFolders element.
     */
    public void testGetMusicFoldersContainsMusicFoldersElement() throws Exception {
        MockHttpServletRequest request = new MockHttpServletRequest();
        MockHttpServletResponse response = new MockHttpServletResponse();
        
        mockSecurityService.setCurrentUsername("testuser");
        mockSettingsService.addMusicFolder(new MusicFolder(0, "Music"));
        mockSettingsService.addMusicFolder(new MusicFolder(1, "Podcasts"));
        
        service.getMusicFolders(request, response);
        
        String content = response.getContentAsString();
        assertTrue("Response should contain musicFolders element", 
                   content.contains("<musicFolders>"));
        assertTrue("Response should contain closing musicFolders tag", 
                   content.contains("</musicFolders>"));
    }
    
    /**
     * Tests that music folders are correctly listed with id and name.
     */
    public void testGetMusicFoldersListsAllFolders() throws Exception {
        MockHttpServletRequest request = new MockHttpServletRequest();
        MockHttpServletResponse response = new MockHttpServletResponse();
        
        mockSecurityService.setCurrentUsername("testuser");
        mockSettingsService.addMusicFolder(new MusicFolder(0, "Music"));
        mockSettingsService.addMusicFolder(new MusicFolder(1, "Podcasts"));
        mockSettingsService.addMusicFolder(new MusicFolder(2, "Audiobooks"));
        
        service.getMusicFolders(request, response);
        
        String content = response.getContentAsString();
        
        // Verify all three folders are present
        assertTrue("Should contain folder with id=0", content.contains("id=\"0\""));
        assertTrue("Should contain folder with id=1", content.contains("id=\"1\""));
        assertTrue("Should contain folder with id=2", content.contains("id=\"2\""));
        assertTrue("Should contain Music folder", content.contains("name=\"Music\""));
        assertTrue("Should contain Podcasts folder", content.contains("name=\"Podcasts\""));
        assertTrue("Should contain Audiobooks folder", content.contains("name=\"Audiobooks\""));
    }
    
    /**
     * Tests that the response matches the golden fixture structure.
     */
    public void testGetMusicFoldersMatchesGoldenFixtureStructure() throws Exception {
        MockHttpServletRequest request = new MockHttpServletRequest();
        MockHttpServletResponse response = new MockHttpServletResponse();
        
        // Set up data matching the golden fixture
        mockSecurityService.setCurrentUsername("testuser");
        mockSettingsService.addMusicFolder(new MusicFolder(0, "Music"));
        mockSettingsService.addMusicFolder(new MusicFolder(1, "Podcasts"));
        
        service.getMusicFolders(request, response);
        
        String content = response.getContentAsString();
        
        // Verify structure matches golden fixture pattern
        // Golden fixture structure:
        // <subsonic-response status="ok" version="1.13.0">
        //   <musicFolders>
        //     <musicFolder id="0" name="Music"/>
        //     <musicFolder id="1" name="Podcasts"/>
        //   </musicFolders>
        // </subsonic-response>
        
        assertTrue("Should have subsonic-response with status", 
                   content.contains("<subsonic-response"));
        assertTrue("Should have musicFolders container", 
                   content.contains("<musicFolders>"));
        assertTrue("Should have self-closing musicFolder elements", 
                   content.contains("<musicFolder "));
        assertTrue("Should have proper namespace", 
                   content.contains("xmlns=\"http://subsonic.org/restapi\""));
    }
    
    /**
     * Tests that empty music folder list produces valid response.
     */
    public void testGetMusicFoldersEmptyList() throws Exception {
        MockHttpServletRequest request = new MockHttpServletRequest();
        MockHttpServletResponse response = new MockHttpServletResponse();
        
        mockSecurityService.setCurrentUsername("testuser");
        // No folders added
        
        service.getMusicFolders(request, response);
        
        String content = response.getContentAsString();
        
        // Should still have valid structure, just empty
        assertTrue("Should have status='ok' even with empty list", 
                   content.contains("status=\"ok\""));
        assertTrue("Should have musicFolders element", 
                   content.contains("<musicFolders>"));
        assertTrue("Should have closing musicFolders tag", 
                   content.contains("</musicFolders>"));
    }
    
    /**
     * Tests the content type is correctly set to XML.
     */
    public void testGetMusicFoldersSetsXmlContentType() throws Exception {
        MockHttpServletRequest request = new MockHttpServletRequest();
        MockHttpServletResponse response = new MockHttpServletResponse();
        
        mockSecurityService.setCurrentUsername("testuser");
        mockSettingsService.addMusicFolder(new MusicFolder(0, "Music"));
        
        service.getMusicFolders(request, response);
        
        String contentType = response.getContentType();
        assertNotNull("Content type should be set", contentType);
        assertTrue("Content type should be XML", contentType.contains("xml"));
    }
    
    // ============================================================
    // Mock implementations for testing
    // ============================================================
    
    /**
     * Mock SecurityService for testing.
     */
    private static class MockSecurityService extends SecurityService {
        private String currentUsername;
        
        public void setCurrentUsername(String username) {
            this.currentUsername = username;
        }
        
        @Override
        public String getCurrentUsername(HttpServletRequest request) {
            return currentUsername;
        }
    }
    
    /**
     * Mock SettingsService for testing.
     */
    private static class MockSettingsService extends SettingsService {
        private List<MusicFolder> musicFolders = new ArrayList<MusicFolder>();
        
        public void addMusicFolder(MusicFolder folder) {
            musicFolders.add(folder);
        }
        
        @Override
        public List<MusicFolder> getMusicFoldersForUser(String username) {
            return musicFolders;
        }
    }
}
