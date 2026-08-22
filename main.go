// Command ackermann-st is a small, self-contained calculator for the
// Ackermann steering geometry of a four-wheel vehicle. Given the wheelbase L,
// the track width W, and the inner-wheel steer angle, it computes the outer
// steer angle and the turning radius, and serves the same computation over HTTP
// with a browser UI.
//
// Examples:
//
//	go run . --L 2.7 --W 1.5 --deltaI 30
//	go run . -http :8080
package main

import (
	"encoding/json"
	"flag"
	"log"
	"math"
	"net/http"

	"ackermann-st/internal/geom"
)

func main() {
	httpAddr := flag.String("http", "", "HTTP listen address; enables the web server when set (e.g. :8080)")
	l := flag.Float64("L", 2.7, "wheelbase in metres")
	w := flag.Float64("W", 1.5, "track width in metres")
	deltaI := flag.Float64("deltaI", 30, "inner steer angle in degrees")
	flag.Parse()

	if *httpAddr != "" {
		srv := newServer(*httpAddr)
		log.Printf("ackermann-st listening on %s", *httpAddr)
		log.Fatal(srv.run())
	}

	out, err := geom.Compute(geom.Input{L: *l, W: *w, DeltaI: *deltaI})
	if err != nil {
		log.Fatalf("error: %v", err)
	}
	b, _ := json.MarshalIndent(out, "", "  ")
	log.Println(string(b))
}

type server struct{ addr string }

func newServer(addr string) *server { return &server{addr: addr} }

func (s *server) run() error {
	return http.ListenAndServe(s.addr, s.routes())
}

func (s *server) routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/steer", s.handleSteer)
	mux.HandleFunc("/api/radii", s.handleRadii)
	mux.Handle("/", http.FileServer(http.Dir("web")))
	return mux
}

func (s *server) handleSteer(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, "method not allowed; use POST /api/steer", http.StatusMethodNotAllowed)
		return
	}
	var in geom.Input
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, "invalid JSON body: "+err.Error(), http.StatusBadRequest)
		return
	}
	out, err := geom.Compute(in)
	if err != nil {
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, out)
}

// handleRadii returns the four wheel turning radii about the instantaneous
// centre (the rear-axle midpoint). The rear wheels sit at radius R∓w/2; the
// front wheels are a wheelbase L further forward, so their radii are the
// hypotenuse sqrt((R∓w/2)² + L²). Matches the closed-form Ackermann layout.
func (s *server) handleRadii(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, "method not allowed; use POST /api/radii", http.StatusMethodNotAllowed)
		return
	}
	var in geom.Input
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, "invalid JSON body: "+err.Error(), http.StatusBadRequest)
		return
	}
	out, err := geom.Compute(in)
	if err != nil {
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}
	radii := map[string]float64{
		"rear_inner":  out.R - in.W/2.0,
		"rear_outer":  out.R + in.W/2.0,
		"front_inner": math.Hypot(out.R-in.W/2.0, in.L),
		"front_outer": math.Hypot(out.R+in.W/2.0, in.L),
		"ic_radius":   out.R,
	}
	writeJSON(w, radii)
}

func writeError(w http.ResponseWriter, msg string, code int) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}
