package jwhttp

import (
	"encoding/json"
	"github.com/dorianjunior/jwapi/libjw/structs"
	"net/url"
)

func ApisPubMediaGETPUBMEDIALINKS(language, pub, format, issue string) (data structs.ApisPubMediaGETPUBMEDIALINKS, status []structs.ApisStatus) {
	q := url.Values{"langwritten": {language}, "pub": {pub}, "fileformat": {format}, "output": {"json"}}
	if issue != "" {
		q.Set("issue", issue)
	}
	body := httpGet("https://app.jw-cdn.org/apis/pub-media/GETPUBMEDIALINKS?" + q.Encode())
	if len(body) > 0 && body[0] == '[' {
		json.Unmarshal(body, &status)
	} else {
		json.Unmarshal(body, &data)
	}
	return
}
