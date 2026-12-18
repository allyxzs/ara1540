package main

const DEMO_JSON = "{\"referenceDate\": \"2026-12-18\", \"needs\": [\"mobility\", \"transport\", \"work\"], \"barriers\": [{\"label\": \"Building entrance steps only\", \"category\": \"mobility\", \"severity\": 5}, {\"label\": \"Bus stop without level boarding\", \"category\": \"transport\", \"severity\": 4}, {\"label\": \"No screen-reader friendly forms\", \"category\": \"digital\", \"severity\": 3}, {\"label\": \"Accessible restroom locked\", \"category\": \"mobility\", \"severity\": 2}]}"


type Metric struct {
	Label string `json:"label"`
	Value string `json:"value"`
}
type Row struct {
	Name   string  `json:"name"`
	Detail string  `json:"detail"`
	Status string  `json:"status"`
	Value  float64 `json:"value"`
}
type Summary struct {
	Headline string   `json:"headline"`
	Status   string   `json:"status"`
	Metrics  []Metric `json:"metrics"`
	Rows     []Row    `json:"rows"`
	Actions  []string `json:"actions"`
}
