package server

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/Dellmort/webserver/internal/models"
	"github.com/go-pdf/fpdf"
)

func (s *server) handlerAvailabilitySite() http.HandlerFunc {
	type req struct {
		Links []string `json:"links"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		defer func() {
			_ = r.Body.Close()
		}()

		rq := req{}
		if err := json.NewDecoder(r.Body).Decode(&rq); err != nil {
			s.respond(w, http.StatusBadRequest, "json unmarshal error")
			return
		}

		chLinks := make(chan string, len(rq.Links))
		res := make(chan map[string]string, 1)
		for _, v := range rq.Links {
			chLinks <- v
		}
		close(chLinks)

		if !s.stopping.Load() {
			go s.availabilityWorker(ctx, chLinks, res)
			defer s.wg.Done()
		} else {
			task := models.Task{
				Type: "availablesites",
				CheckSite: models.CheckSite{
					Sites: rq.Links,
				},
			}
			s.pending = append(s.pending, task)
			s.respond(w, http.StatusOK, "saved")
			return
		}

		select {
		case <-ctx.Done():
			s.respond(w, http.StatusServiceUnavailable, nil)
			return
		case result := <-res:
			if len(result) == 0 {
				s.respond(w, http.StatusBadRequest, nil)
				return
			}

			id, err := s.storage.Create(result)
			if err != nil {
				s.respond(w, http.StatusInternalServerError, "create file to db failed")
			}

			s.respond(w, http.StatusOK, map[string]any{
				"links": result,
				"id":    id,
			})
		}
	}
}

func (s *server) availabilityWorker(ctx context.Context, chLinks <-chan string, respond chan<- map[string]string) {
	s.wg.Add(1)
	var (
		mu sync.Mutex
		wg sync.WaitGroup
	)
	// TODO: sync.Map
	m := make(map[string]string)
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	if s.stopping.Load() {
		respond <- m
		return
	}

	wg.Add(len(chLinks))
	for link := range chLinks {
		select {
		case <-ctx.Done():
			return
		default:
		}

		go func(m map[string]string, link string) {
			defer wg.Done()
			url := "http://" + link

			resp, err := client.Head(url)
			if err != nil || resp.StatusCode >= 400 {
				mu.Lock()
				m[link] = "not available"
				mu.Unlock()
				return
			}
			resp.Body.Close()

			mu.Lock()
			m[link] = "available"
			mu.Unlock()
		}(m, link)
	}
	wg.Wait()

	respond <- m
}

func (s *server) handlerSendPDF() http.HandlerFunc {
	type req struct {
		IDs []int `json:"link_list"`
	}

	return func(w http.ResponseWriter, r *http.Request) {
		rq := req{}
		ctx := r.Context()
		defer func() {
			_ = r.Body.Close()
		}()

		if err := json.NewDecoder(r.Body).Decode(&rq); err != nil {
			s.respond(w, http.StatusBadRequest, nil)
			return
		}

		sites := s.storage.Get(rq.IDs)
		if len(sites) == 0 {
			s.respond(w, http.StatusBadRequest, "no data")
			return
		}

		chTask := make(chan *models.SiteLinks, len(sites))
		respond := make(chan []string)
		if !s.stopping.Load() {
			select {
			case <-ctx.Done():
				return
			default:
			}
			go func() {
				for _, site := range sites {
					chTask <- site
				}
				close(chTask)
			}()
			go s.workerCreaterPDF(ctx, chTask, respond)
			defer s.wg.Done()
		} else {
			s.pending = append(s.pending, models.Task{
				Type: "PDF",
				CheckPDF: models.CheckPDF{
					IDs: rq.IDs,
				},
			})
			s.respond(w, http.StatusOK, "saved")
			return
		}

		result := <-respond
		if len(result) < 1 {
			s.respond(w, http.StatusBadRequest, nil)
			return
		}

		buf, err := CreatePDF(result)
		if err != nil {
			_ = s.respond(w, http.StatusInternalServerError, "create pdf file failed")
		}

		w.Header().Set("Content-Type", "application/pdf")
		w.Header().Set("Content-Disposition", "attachment; filename=\"file.pdf\"")
		w.WriteHeader(http.StatusOK)
		_, err = w.Write(buf.Bytes())
		if err != nil {
			s.respond(w, http.StatusInternalServerError, err)
		}
	}
}

func (s *server) workerCreaterPDF(ctx context.Context, sites chan *models.SiteLinks, respond chan []string) {
	s.wg.Add(1)

	res := make([]string, 0, len(sites))
	for siteLink := range sites {
		select {
		case <-ctx.Done():
			return
		default:
		}
		for site, aval := range siteLink.Sites {
			res = append(res, fmt.Sprintf("%s: %s", site, aval))
		}
	}

	respond <- res
}

func CreatePDF(s []string) (*bytes.Buffer, error) {
	pdfg := fpdf.New(fpdf.OrientationPortrait, fpdf.UnitPoint, fpdf.PageSizeA4, "")
	pdfg.SetFont("Courier", "", 16)
	pdfg.AddPage()
	pdfg.SetTextColor(0, 0, 0)

	text := strings.Join(s, "\n")
	pdfg.MultiCell(0, 30, text, "", "", false)

	buf := new(bytes.Buffer)
	err := pdfg.Output(buf)
	if err != nil {
		return nil, fmt.Errorf("pdf output error: %w", err)
	}

	return buf, nil
}
