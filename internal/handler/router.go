package handler

import (
	"encoding/json"
	"net/http"
	"regexp"
)

type Route struct {
    Pattern *regexp.Regexp
    Handler http.Handler
    Methods []string
}

type Router struct {
    routes []Route
}

func NewRouter() *Router {
    return &Router{}
}

func (r *Router) AddRoute(pattern string, handler http.Handler, methods ...string) {
    r.routes = append(r.routes, Route{
        Pattern: regexp.MustCompile(pattern),
        Handler: handler,
        Methods: methods,
    })
}

func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
    for _, route := range r.routes {
        if route.Pattern.MatchString(req.URL.Path) {
            if len(route.Methods) > 0 {
                methodAllowed := false
                for _, method := range route.Methods {
                    if req.Method == method {
                        methodAllowed = true
                        break
                    }
                }
                if !methodAllowed {
                    http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
                    return
                }
            }
            
            route.Handler.ServeHTTP(w, req)
            return
        }
    }
    
    http.NotFound(w, req)
}

func JSONResponse(w http.ResponseWriter, status int, data interface{}) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    if data != nil {
        json.NewEncoder(w).Encode(data)
    }
}

func JSONError(w http.ResponseWriter, status int, message string) {
    JSONResponse(w, status, map[string]string{"error": message})
}