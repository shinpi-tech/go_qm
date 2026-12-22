package qm

import (
	"go.mongodb.org/mongo-driver/v2/bson"
)

type Query struct {
	Match bson.M
	Sort  bson.D
	Page  int
	Limit int
}

func Search(query map[string]string) (Query, error) {
	res := Query{
		Match: bson.M{},
		Sort:  parseSort(query["sort"]),
		Page:  1,
		Limit: 30,
	}

	for k, v := range query {
		switch k {
		case "limit":
			processPagination(v, query["page"], &res)
		case "page", "sort":
			continue
		default:
			processMatch(k, v, &res)
		}
	}

	return res, nil
}
