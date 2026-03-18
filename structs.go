package shodan

type SearchResult struct {
	Matches []Match            `json:"matches"`
	Facets  map[string][]Facet `json:"facets"`
	Total   int                `json:"total"`
}

type Match struct {
	Product   string   `json:"product"`
	Hash      int      `json:"hash"`
	IP        int64    `json:"ip"`
	Org       string   `json:"org"`
	ISP       string   `json:"isp"`
	Transport string   `json:"transport"`
	CPE       []string `json:"cpe"`
	Data      string   `json:"data"`
	ASN       string   `json:"asn"`
	Port      int      `json:"port"`
	Hostnames []string `json:"hostnames"`
	Location  Location `json:"location"`
	Timestamp string   `json:"timestamp"`
	Domains   []string `json:"domains"`
	Http      Http     `json:"http"`
	OS        *string  `json:"os"`
	Shodan    Shodan   `json:"_shodan"`
	IPStr     string   `json:"ip_str"`
}

type Location struct {
	City         string  `json:"city"`
	RegionCode   string  `json:"region_code"`
	AreaCode     *int    `json:"area_code"`
	Longitude    float64 `json:"longitude"`
	CountryCode3 *string `json:"country_code3"`
	Latitude     float64 `json:"latitude"`
	PostalCode   *string `json:"postal_code"`
	DmaCode      int     `json:"dma_code"`
	CountryCode  string  `json:"country_code"`
	CountryName  string  `json:"country_name"`
}

type Http struct {
	RobotsHash      *int                   `json:"robots_hash"`
	Redirects       []interface{}          `json:"redirects"`
	SecurityTxt     *string                `json:"securitytxt"`
	Title           string                 `json:"title"`
	SitemapHash     *int                   `json:"sitemap_hash"`
	Robots          *string                `json:"robots"`
	Server          string                 `json:"server"`
	Host            string                 `json:"host"`
	HTML            string                 `json:"html"`
	Location        string                 `json:"location"`
	Components      map[string]interface{} `json:"components"`
	SecurityTxtHash *int                   `json:"securitytxt_hash"`
	Sitemap         *string                `json:"sitemap"`
	HTMLHash        int                    `json:"html_hash"`
}

type Shodan struct {
	Crawler string                 `json:"crawler"`
	Ptr     bool                   `json:"ptr"`
	ID      string                 `json:"id"`
	Module  string                 `json:"module"`
	Options map[string]interface{} `json:"options"`
}

type Facet struct {
	Count int    `json:"count"`
	Value string `json:"value"`
}

type GetInfoResponse struct {
	Member      bool   `json:"member"`
	Credits     int    `json:"credits"`
	DisplayName string `json:"display_name"`
	Created     string `json:"created"`
}
