package handler

import (
    "fmt"
    "net/http"
    "regexp"
    "strconv"
)

func ParseIDFromRequest(r *http.Request, pattern *regexp.Regexp) (uint, error) {
    matches := pattern.FindStringSubmatch(r.URL.Path)
    if len(matches) < 2 {
        return 0, fmt.Errorf("invalid ID")
    }
    
    id, err := strconv.ParseUint(matches[1], 10, 32)
    if err != nil {
        return 0, err
    }
    
    return uint(id), nil
}