package service

import (
	"errors"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"aipath/backend/internal/catalog/dto"
	"aipath/backend/pkg/utils"
)

const (
	defaultPage  = 1
	defaultLimit = 20
	maxPage      = 10000
	maxLimit     = 100
)

var (
	uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	slugPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
)

// ErrInvalidQuery describes a malformed or unsupported public query.
var ErrInvalidQuery = errors.New("invalid catalog request")

func ListQuery(rawQuery string, filters ...string) (dto.ListQuery, error) {
	params, err := readParams(rawQuery, append([]string{"locale", "page", "limit"}, filters...))
	if err != nil {
		return dto.ListQuery{}, err
	}

	locale, err := readLocale(params)
	if err != nil {
		return dto.ListQuery{}, err
	}
	page, err := readBoundedInt(params, "page", defaultPage, maxPage)
	if err != nil {
		return dto.ListQuery{}, err
	}
	limit, err := readBoundedInt(params, "limit", defaultLimit, maxLimit)
	if err != nil {
		return dto.ListQuery{}, err
	}

	q := dto.ListQuery{
		Locale:   locale,
		Page:     page,
		Limit:    limit,
		DomainID: params.Get("domainId"),
		PathID:   params.Get("pathId"),
		Level:    params.Get("level"),
		Type:     params.Get("type"),
		Category: strings.TrimSpace(params.Get("category")),
	}
	if params.Has("domainId") && !uuidPattern.MatchString(q.DomainID) ||
		params.Has("pathId") && !uuidPattern.MatchString(q.PathID) {
		return dto.ListQuery{}, ErrInvalidQuery
	}
	if params.Has("level") && !slices.Contains([]string{"beginner", "intermediate", "advanced"}, q.Level) {
		return dto.ListQuery{}, ErrInvalidQuery
	}
	types := []string{"prompt", "code", "sql", "command", "text", "external_link"}
	if params.Has("type") && !slices.Contains(types, q.Type) {
		return dto.ListQuery{}, ErrInvalidQuery
	}
	if params.Has("category") &&
		(len(q.Category) == 0 || len(q.Category) > 80 || !utf8.ValidString(q.Category) ||
			strings.ContainsFunc(q.Category, unicode.IsControl)) {
		return dto.ListQuery{}, ErrInvalidQuery
	}

	return q, nil
}

func DetailQuery(rawQuery, value string, allowSlug bool) (dto.Identifier, string, error) {
	params, err := readParams(rawQuery, []string{"locale"})
	if err != nil {
		return dto.Identifier{}, "", err
	}
	locale, err := readLocale(params)
	if err != nil {
		return dto.Identifier{}, "", err
	}
	if uuidPattern.MatchString(value) {
		return dto.Identifier{Value: strings.ToLower(value), IsID: true}, locale, nil
	}
	if allowSlug && len(value) <= 120 && slugPattern.MatchString(value) {
		return dto.Identifier{Value: value}, locale, nil
	}
	return dto.Identifier{}, "", ErrInvalidQuery
}

func readParams(rawQuery string, allowed []string) (url.Values, error) {
	if len(rawQuery) > 1024 {
		return nil, ErrInvalidQuery
	}
	params, err := url.ParseQuery(rawQuery)
	if err != nil {
		return nil, ErrInvalidQuery
	}
	for key, values := range params {
		if !slices.Contains(allowed, key) || len(values) != 1 {
			return nil, ErrInvalidQuery
		}
	}
	return params, nil
}

func readLocale(params url.Values) (string, error) {
	if !params.Has("locale") {
		return "en", nil
	}
	locale := params.Get("locale")
	switch locale {
	case "en", "km", "ms", "ar":
		return locale, nil
	default:
		return "", ErrInvalidQuery
	}
}

func readBoundedInt(params url.Values, name string, defaultValue, maxValue int) (int, error) {
	if !params.Has(name) {
		return defaultValue, nil
	}
	value, ok := utils.BoundedInt(params.Get(name), 1, maxValue, defaultValue)
	if !ok {
		return 0, ErrInvalidQuery
	}
	return value, nil
}
