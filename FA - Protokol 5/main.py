import requests
from bs4 import BeautifulSoup
from urllib.parse import urljoin, urlparse, urlunparse
import time
import re

# Set a user-agent to avoid being blocked by some websites and to identify the crawler.
HEADERS = {
    'User-Agent': 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36'
}

class WebCrawler:
    """
    A simple web crawler that uses requests to fetch pages and BeautifulSoup to parse them.
    It respects a maximum depth and stays within the initial domain.
    """
    def __init__(self, start_url, max_depth=2):
        # The starting URL for the crawl
        self.start_url = self._normalize_url(start_url)
        # The base domain to restrict the crawl
        self.base_domain = urlparse(self.start_url).netloc
        # Set of visited URLs to avoid infinite loops and re-crawling
        self.visited_urls = set()
        # Maximum crawl depth (0 = starting page only, 1 = starting page + its links, etc.)
        self.max_depth = max_depth
        # List to store the results (e.g., URL and title)
        self.results = []
        
        print(f"Crawler initialized for: {self.base_domain}")
        print(f"Max depth set to: {self.max_depth}")

    def _normalize_url(self, url):
        """
        Normalizes a URL by cleaning fragments and ensuring http/https scheme.
        """
        # Parse the URL
        parsed_url = urlparse(url)
        # Remove the fragment (the part after #) as it refers to the same page
        path = re.sub(r'/$', '', parsed_url.path) # Remove trailing slash
        
        # Reconstruct the URL without query parameters or fragment
        normalized = urlunparse((
            parsed_url.scheme or 'http',
            parsed_url.netloc,
            path,
            '', # params
            '', # query
            ''  # fragment
        ))
        return normalized

    def _is_valid(self, url):
        """
        Checks if a URL is valid, not visited, and within the base domain.
        """
        parsed_url = urlparse(url)
        
        # 1. Check if the scheme is http or https
        if parsed_url.scheme not in ('http', 'https'):
            return False

        # 2. Check if the domain matches the base domain
        if parsed_url.netloc != self.base_domain:
            return False
            
        # 3. Check if the normalized URL has already been visited
        if self._normalize_url(url) in self.visited_urls:
            return False

        return True

    def _get_page_data(self, url):
        """
        Fetches the page content and parses it for links.
        Returns a tuple of (title, links_on_page) or (None, []) on failure.
        """
        try:
            print(f"  -> Fetching: {url}")
            # Use a timeout for safety
            response = requests.get(url, headers=HEADERS, timeout=10)
            
            # Raise an exception for bad status codes (4xx or 5xx)
            response.raise_for_status() 
            
            # Check for non-HTML content (e.g., images, PDFs)
            content_type = response.headers.get('Content-Type', '')
            if 'text/html' not in content_type:
                print(f"  -> Skipping non-HTML content: {content_type}")
                return None, []

            soup = BeautifulSoup(response.content, 'html.parser')
            
            # Extract the page title
            title = soup.title.string.strip() if soup.title else 'No Title'

            # Extract all 'a' tags for links
            links = []
            for a_tag in soup.find_all('a', href=True):
                href = a_tag['href']
                # Convert relative links to absolute links
                absolute_url = urljoin(url, href)
                links.append(absolute_url)
                
            return title, links

        except requests.exceptions.RequestException as e:
            print(f"  -> Error crawling {url}: {e}")
            return None, []
        except Exception as e:
            print(f"  -> An unexpected error occurred on {url}: {e}")
            return None, []

    def crawl(self, url=None, current_depth=0):
        """
        The main recursive crawling function.
        """
        # If no URL is provided, start with the initial URL
        if url is None:
            url = self.start_url

        # Normalize the URL and check if it's already visited or invalid
        normalized_url = self._normalize_url(url)
        if not self._is_valid(normalized_url):
            # Check if it's already visited (the _is_valid check is redundant here, but good for clarity)
            if normalized_url in self.visited_urls:
                print(f"  -> Already visited: {normalized_url}")
            return
        
        # Check if we have exceeded the maximum allowed depth
        if current_depth > self.max_depth:
            print(f"  -> Depth limit reached for: {url}")
            return

        # Mark the URL as visited immediately
        self.visited_urls.add(normalized_url)
        print(f"[{current_depth}/{self.max_depth}] Crawling: {normalized_url}")

        # 1. Fetch data from the current URL
        title, links = self._get_page_data(normalized_url)

        if title:
            self.results.append({
                'url': normalized_url,
                'title': title,
                'depth': current_depth
            })

        # 2. Recursively crawl the discovered links
        for link in links:
            # Only proceed if the link is valid (same domain, not visited)
            if self._is_valid(self._normalize_url(link)):
                # Introduce a small delay to be polite to the server
                time.sleep(0.1) 
                # Recursively call crawl for the next depth level
                self.crawl(link, current_depth + 1)

    def print_results(self):
        """
        Prints the collected results in a formatted list.
        """
        if not self.results:
            print("\nNo results collected. Check the starting URL and domain restrictions.")
            return

        print("\n" + "="*50)
        print(f"Crawl Results for {self.base_domain} ({len(self.results)} pages found)")
        print("="*50)
        
        # Sort results by depth for a cleaner output
        sorted_results = sorted(self.results, key=lambda x: x['depth'])
        
        for i, res in enumerate(sorted_results, 1):
            print(f"{i}. [Depth: {res['depth']}] Title: '{res['title']}'\n   URL: {res['url']}\n")
            
# --- Main Execution Block ---
if __name__ == "__main__":
    # IMPORTANT: Use a website that you own or have permission to crawl.
    # Crawling public websites without permission can violate their Terms of Service.
    # A safe target for testing can be a local server or a sandbox site.

    # Example 1: Use a test page for demonstration (e.g., a documentation site)
    # The depth limit (max_depth=2) will ensure it doesn't run too long.
    START_URL = "http://books.toscrape.com/"
    
    # Example 2: To test a shallow crawl on a different domain, uncomment and use this:
    # START_URL = "https://en.wikipedia.org/wiki/Web_crawler"

    # Set the max depth. 0 = only the starting page. 1 = start + links on start. 
    MAX_CRAWL_DEPTH = 1 # Set to 1 for quick testing. Increase to 2 or 3 for more results.

    try:
        # Create the crawler instance
        crawler = WebCrawler(START_URL, max_depth=MAX_CRAWL_DEPTH)
        
        # Start the crawl
        crawler.crawl()
        
        # Display the findings
        crawler.print_results()

    except Exception as e:
        print(f"\nFATAL ERROR during execution: {e}")
    finally:
        print("\nCrawl finished.")
