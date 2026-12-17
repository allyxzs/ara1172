
package main

import ("net/http"; "net/http/httptest"; "strings"; "testing")

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if !strings.Contains(rec.Body.String(), `"agente":"ara1172"`) || !strings.Contains(rec.Body.String(), `"porta":11720`) {
		t.Fatal(rec.Body.String()) }
}
func TestDemoAPI(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo?lang=pt", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "semana") { t.Fatal(rec.Body.String()) }
}
