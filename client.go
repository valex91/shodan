package shodan

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

const BASE_URL = "https://api.shodan.io"

type ShodanClient struct {
	authenticatedBaseUrl *url.URL
}

type GetInfoResponse struct {
	Member      bool   `json:"member"`
	Credits     int    `json:"credits"`
	DisplayName string `json:"display_name"`
	Created     string `json:"created"`
}

func (clientInstance *ShodanClient) buildURL(paths ...string) string {
	return clientInstance.authenticatedBaseUrl.JoinPath(paths...).String()
}

func (clientInstance *ShodanClient) GetAndDecode(url string, decoder any) error {
	var err error
	res, resErr := http.Get(url)

	if resErr != nil {
		fmt.Println(resErr)
	}
	defer res.Body.Close()
	err = json.NewDecoder(res.Body).Decode(decoder)

	return err
}

func (clientInstance *ShodanClient) GetInfo() *GetInfoResponse {
	url := clientInstance.buildURL("account", "profile")
	var getInfoResponseBody GetInfoResponse
	getNDecodeErr := clientInstance.GetAndDecode(url, &getInfoResponseBody)

	if getNDecodeErr != nil {
		fmt.Println(getNDecodeErr)
	}

	return &getInfoResponseBody
}

func New(apiKey string) *ShodanClient {
	url, _ := url.Parse(BASE_URL)
	urlQueryParams := url.Query()
	urlQueryParams.Add("key", apiKey)
	url.RawQuery = urlQueryParams.Encode()

	return &ShodanClient{authenticatedBaseUrl: url}
}
