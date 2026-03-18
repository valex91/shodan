// Package shodan
package shodan

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

const BASE_URL = "https://api.shodan.io"

type ShodanClient struct {
	authenticatedBaseUrl *url.URL
}

func (clientInstance *ShodanClient) buildURL(paths ...string) *url.URL {
	return clientInstance.authenticatedBaseUrl.JoinPath(paths...)
}

func (clientInstance *ShodanClient) GetAndDecode(url string, decoder any) error {
	var err error
	res, resErr := http.Get(url)

	if resErr != nil || res.StatusCode > 399 {
		fmt.Println(resErr, res.StatusCode)
	}
	defer res.Body.Close()
	err = json.NewDecoder(res.Body).Decode(decoder)

	return err
}

func (clientInstance *ShodanClient) GetInfo() *GetInfoResponse {
	url := clientInstance.buildURL("account", "profile")
	var getInfoResponseBody GetInfoResponse
	getNDecodeErr := clientInstance.GetAndDecode(url.String(), &getInfoResponseBody)

	if getNDecodeErr != nil {
		fmt.Println(getNDecodeErr)
	}

	return &getInfoResponseBody
}

func createParamString(paramMap map[string]string) string {
	var builderString []string

	for key, value := range paramMap {
		builderString = append(builderString, fmt.Sprintf("%s:%s", key, value))
	}

	return strings.Join(builderString, ",")
}

func (clientInstance *ShodanClient) Search(query map[string]string, facets map[string]string) *SearchResult {
	url := clientInstance.buildURL("shodan", "host", "search")

	queryString := createParamString(query)
	facetString := createParamString(facets)

	q := url.Query()
	q.Add("query", queryString)
	q.Add("facets", facetString)
	url.RawQuery = q.Encode()

	var searchResults SearchResult

	decodeErr := clientInstance.GetAndDecode(url.String(), &searchResults)

	if decodeErr != nil {
		fmt.Println(decodeErr)
	}
	return &searchResults
}

func New(apiKey string) *ShodanClient {
	url, _ := url.Parse(BASE_URL)
	urlQueryParams := url.Query()
	urlQueryParams.Add("key", apiKey)
	url.RawQuery = urlQueryParams.Encode()

	return &ShodanClient{authenticatedBaseUrl: url}
}
