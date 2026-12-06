package search

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strings"

	"homelab-zimweb/internal/archive"
)

func decodeResults(body []byte, origin, prefix string) ([]Row, string, error) {
	var feed struct {
		XMLName  xml.Name `xml:"rss"`
		Channels []struct {
			Total string `xml:"totalResults"`
			Items []struct {
				Title       string `xml:"title"`
				Link        string `xml:"link"`
				Description string `xml:"description"`
			} `xml:"item"`
		} `xml:"channel"`
	}
	decoder := xml.NewDecoder(bytes.NewReader(body))
	if err := decoder.Decode(&feed); err != nil {
		return nil, "", err
	}
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, "", err
		}
		if data, ok := token.(xml.CharData); ok && strings.TrimSpace(string(data)) == "" {
			continue
		}
		if _, ok := token.(xml.Comment); ok {
			continue
		}
		return nil, "", fmt.Errorf("trailing search XML")
	}
	if len(feed.Channels) != 1 || len(feed.Channels[0].Items) > 20 {
		return nil, "", fmt.Errorf("invalid search channel or row count")
	}
	channel := feed.Channels[0]
	rows := make([]Row, 0, len(channel.Items))
	for _, item := range channel.Items {
		link, err := archive.PublicURL(origin, prefix, item.Link)
		if err != nil {
			return nil, "", err
		}
		snippet, err := plainSnippet(item.Description)
		if err != nil {
			return nil, "", err
		}
		rows = append(rows, Row{Title: item.Title, URL: link, Snippet: snippet})
	}
	return rows, strings.TrimSpace(channel.Total), nil
}

func plainSnippet(value string) (string, error) {
	decoder := xml.NewDecoder(strings.NewReader("<snippet>" + value + "</snippet>"))
	decoder.Strict, decoder.AutoClose, decoder.Entity = false, xml.HTMLAutoClose, xml.HTMLEntity
	var text strings.Builder
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			return text.String(), nil
		}
		if err != nil {
			return "", err
		}
		if data, ok := token.(xml.CharData); ok {
			text.Write(data)
		}
	}
}

func unavailable(body []byte) bool {
	// Kiwix 3.8.2 emits this unterminated declaration in its XML error envelope.
	body = bytes.TrimPrefix(body, []byte("<?xml version=\"1.0\" encoding=\"UTF-8\">\n"))
	decoder := xml.NewDecoder(bytes.NewReader(body))
	var message, detail string
	seen := 0
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return false
		}
		if element, ok := token.(xml.StartElement); ok {
			switch element.Name.Local {
			case "error":
				if message != "" || decoder.DecodeElement(&message, &element) != nil {
					return false
				}
			case "detail":
				if detail != "" || decoder.DecodeElement(&detail, &element) != nil {
					return false
				}
			default:
				return false
			}
			seen++
		}
	}
	return seen == 2 && message == "Fulltext search unavailable" &&
		detail == "The fulltext search engine is not available for this content."
}
