package helpers

import (
	"net/url"
	"slices"
	"strconv"

	"github.com/semaphoreui/semaphore/db"
)

func QueryParamsForProps(url *url.URL, props db.ObjectProps) (params db.RetrieveQueryParams) {
	sortBy := ""

	if url.Query().Get("sort") != "" {
		i := slices.Index(props.SortableColumns, url.Query().Get("sort"))
		if i != -1 {
			sortBy = props.SortableColumns[i]
		}
	}

	params = db.RetrieveQueryParams{
		SortBy:       sortBy,
		SortInverted: url.Query().Get("order") == "desc",
	}

	return
}

func QueryParams(url *url.URL) db.RetrieveQueryParams {
	return db.RetrieveQueryParams{
		SortBy:       url.Query().Get("sort"),
		SortInverted: url.Query().Get("order") == "desc",
	}
}

// QueryParamsOfTemplate reads the template_id of the query next to the
// sorting: a list narrowed to what is attached to that template. A value that
// is not a number is left out, as no value.
func QueryParamsOfTemplate(url *url.URL, props db.ObjectProps) db.RetrieveQueryParams {
	res := QueryParamsForProps(url, props)

	if id, err := strconv.Atoi(url.Query().Get("template_id")); err == nil {
		res.Ownership.TemplateID = &id
	}

	return res
}
