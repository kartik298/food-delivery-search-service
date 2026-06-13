package elastic

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/elastic/go-elasticsearch/v8"
)

var Client *elasticsearch.Client

const RestaurantIndex = "restaurants"
const MenuIndex = "menu_items"

func Init() {
	url := os.Getenv("ELASTICSEARCH_URL")
	if url == "" {
		url = "http://localhost:9200"
	}
	c, err := elasticsearch.NewClient(elasticsearch.Config{Addresses: []string{url}})
	if err != nil {
		log.Fatal("ES init error:", err)
	}
	Client = c
	createIndices()
}

func createIndices() {
	restaurantMapping := map[string]interface{}{
		"mappings": map[string]interface{}{
			"properties": map[string]interface{}{
				"id":          map[string]interface{}{"type": "keyword"},
				"name":        map[string]interface{}{"type": "text", "analyzer": "standard"},
				"cuisine":     map[string]interface{}{"type": "keyword"},
				"address":     map[string]interface{}{"type": "text"},
				"categories":  map[string]interface{}{"type": "keyword"},
				"price_range": map[string]interface{}{"type": "keyword"},
				"avg_rating":  map[string]interface{}{"type": "float"},
				"is_open":     map[string]interface{}{"type": "boolean"},
				"location":    map[string]interface{}{"type": "geo_point"},
				"suggest": map[string]interface{}{
					"type":                        "completion",
					"analyzer":                    "simple",
					"preserve_separators":         true,
					"preserve_position_increments": true,
					"max_input_length":             50,
				},
			},
		},
	}
	menuMapping := map[string]interface{}{
		"mappings": map[string]interface{}{
			"properties": map[string]interface{}{
				"id":              map[string]interface{}{"type": "keyword"},
				"restaurant_id":   map[string]interface{}{"type": "keyword"},
				"restaurant_name": map[string]interface{}{"type": "text"},
				"name":            map[string]interface{}{"type": "text", "analyzer": "standard"},
				"description":     map[string]interface{}{"type": "text"},
				"price":           map[string]interface{}{"type": "float"},
				"available":       map[string]interface{}{"type": "boolean"},
				"tags":            map[string]interface{}{"type": "keyword"},
			},
		},
	}
	for _, idx := range []struct {
		name    string
		mapping interface{}
	}{
		{RestaurantIndex, restaurantMapping},
		{MenuIndex, menuMapping},
	} {
		data, _ := json.Marshal(idx.mapping)
		res, err := Client.Indices.Create(idx.name, Client.Indices.Create.WithBody(bytes.NewReader(data)))
		if err == nil && res != nil {
			res.Body.Close()
		}
	}
}

func IndexRestaurant(doc map[string]interface{}) error {
	id := fmt.Sprintf("%v", doc["id"])
	data, err := json.Marshal(doc)
	if err != nil {
		return err
	}
	res, err := Client.Index(RestaurantIndex, bytes.NewReader(data),
		Client.Index.WithDocumentID(id),
		Client.Index.WithRefresh("true"),
	)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	return nil
}

func IndexMenuItem(doc map[string]interface{}) error {
	id := fmt.Sprintf("%v", doc["id"])
	data, err := json.Marshal(doc)
	if err != nil {
		return err
	}
	res, err := Client.Index(MenuIndex, bytes.NewReader(data),
		Client.Index.WithDocumentID(id),
		Client.Index.WithRefresh("true"),
	)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	return nil
}

func SearchRestaurants(q, cuisine, priceRange string, minRating float64, lat, lng, radiusKm string, from, size int) ([]map[string]interface{}, error) {
	must := []interface{}{}
	filter := []interface{}{}

	if q != "" {
		must = append(must, map[string]interface{}{
			"multi_match": map[string]interface{}{
				"query":     q,
				"fields":    []string{"name^3", "cuisine^2", "address", "categories"},
				"fuzziness": "AUTO",
			},
		})
	} else {
		must = append(must, map[string]interface{}{"match_all": map[string]interface{}{}})
	}
	if cuisine != "" {
		filter = append(filter, map[string]interface{}{"term": map[string]interface{}{"cuisine": cuisine}})
	}
	if priceRange != "" {
		filter = append(filter, map[string]interface{}{"term": map[string]interface{}{"price_range": priceRange}})
	}
	if minRating > 0 {
		filter = append(filter, map[string]interface{}{"range": map[string]interface{}{"avg_rating": map[string]interface{}{"gte": minRating}}})
	}
	if lat != "" && lng != "" && radiusKm != "" {
		filter = append(filter, map[string]interface{}{
			"geo_distance": map[string]interface{}{
				"distance": radiusKm + "km",
				"location": map[string]interface{}{"lat": lat, "lon": lng},
			},
		})
	}

	query := map[string]interface{}{
		"from": from,
		"size": size,
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must":   must,
				"filter": filter,
			},
		},
		"sort": []interface{}{
			map[string]interface{}{"avg_rating": map[string]interface{}{"order": "desc"}},
			"_score",
		},
	}
	data, _ := json.Marshal(query)
	res, err := Client.Search(
		Client.Search.WithContext(context.Background()),
		Client.Search.WithIndex(RestaurantIndex),
		Client.Search.WithBody(bytes.NewReader(data)),
	)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	return parseHits(res.Body)
}

func Autocomplete(q string) ([]map[string]interface{}, error) {
	query := map[string]interface{}{
		"suggest": map[string]interface{}{
			"restaurant-suggest": map[string]interface{}{
				"prefix": q,
				"completion": map[string]interface{}{
					"field":           "suggest",
					"skip_duplicates": true,
					"size":            8,
					"fuzzy": map[string]interface{}{
						"fuzziness": 1,
					},
				},
			},
		},
	}
	data, _ := json.Marshal(query)
	res, err := Client.Search(
		Client.Search.WithContext(context.Background()),
		Client.Search.WithIndex(RestaurantIndex),
		Client.Search.WithBody(bytes.NewReader(data)),
	)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	var result map[string]interface{}
	json.NewDecoder(res.Body).Decode(&result)
	suggestions := []map[string]interface{}{}
	if suggest, ok := result["suggest"].(map[string]interface{}); ok {
		if rs, ok := suggest["restaurant-suggest"].([]interface{}); ok && len(rs) > 0 {
			if first, ok := rs[0].(map[string]interface{}); ok {
				if opts, ok := first["options"].([]interface{}); ok {
					for _, o := range opts {
						if opt, ok := o.(map[string]interface{}); ok {
							suggestions = append(suggestions, map[string]interface{}{
								"text":   opt["text"],
								"source": opt["_source"],
							})
						}
					}
				}
			}
		}
	}
	return suggestions, nil
}

func SearchMenu(q string, from, size int) ([]map[string]interface{}, error) {
	query := map[string]interface{}{
		"from": from,
		"size": size,
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": []interface{}{
					map[string]interface{}{
						"multi_match": map[string]interface{}{
							"query":     q,
							"fields":    []string{"name^3", "description^2", "tags", "restaurant_name"},
							"fuzziness": "AUTO",
						},
					},
				},
				"filter": []interface{}{
					map[string]interface{}{"term": map[string]interface{}{"available": true}},
				},
			},
		},
	}
	data, _ := json.Marshal(query)
	res, err := Client.Search(
		Client.Search.WithContext(context.Background()),
		Client.Search.WithIndex(MenuIndex),
		Client.Search.WithBody(bytes.NewReader(data)),
	)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	return parseHits(res.Body)
}

func parseHits(body interface{ Read([]byte) (int, error) }) ([]map[string]interface{}, error) {
	var result map[string]interface{}
	json.NewDecoder(body).Decode(&result)
	hits := []map[string]interface{}{}
	if h, ok := result["hits"].(map[string]interface{}); ok {
		if hh, ok := h["hits"].([]interface{}); ok {
			for _, item := range hh {
				if doc, ok := item.(map[string]interface{}); ok {
					if src, ok := doc["_source"].(map[string]interface{}); ok {
						hits = append(hits, src)
					}
				}
			}
		}
	}
	return hits, nil
}
