package service

import (
	"bytes"
	"github.com/phpdave11/gofpdf"
	"net/http"
	"strconv"
	"strings"
	"time"
	"website-availability-checker/internal/domain"
	"website-availability-checker/internal/repo/memory"
)

const (
	httpPrefix  = "http://"
	httpsPrefix = "https://"

	statusAvailable   = "available"
	statusUnavailable = "unavailable"

	clientTimeout = 5 * time.Second
	queueSize     = 100
	workersCount  = 4
)

type LinkService struct {
	storage memory.Repository
	client  *http.Client
	queue   chan int
	workers int
}

func NewLinkService(storage memory.Repository) *LinkService {
	s := &LinkService{
		storage: storage,
		client: &http.Client{
			Timeout: clientTimeout,
		},
		queue:   make(chan int, queueSize),
		workers: workersCount,
	}
	s.startWorkers()
	s.enqueuePending()
	return s
}

func (s *LinkService) CheckLinks(links []string) (int, map[string]string, error) {
	jobID, err := s.storage.CreatePending(links)
	if err != nil {
		return 0, nil, err
	}

	statuses := make(map[string]string, len(links))
	for _, link := range links {
		statuses[link] = s.checkLink(link)
	}

	if err := s.storage.ProcessJob(jobID, statuses); err != nil {
		return 0, nil, err
	}

	return jobID, statuses, nil

}

func (s *LinkService) GenerateReport(list []int) ([]byte, error) {
	data, err := s.storage.GetJobs(list)
	if err != nil {
		return nil, err
	}
	return s.buildPDF(data)
}

func (s *LinkService) Shutdown() {
	close(s.queue)
}

func (s *LinkService) buildPDF(items []domain.Job) ([]byte, error) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()
	pdf.SetFont("Arial", "B", 14)

	for _, item := range items {
		pdf.Cell(0, 8, "Links #"+strconv.Itoa(item.ID))
		pdf.Ln(8)
		for link, status := range item.Result {
			pdf.Cell(0, 6, link+" - "+status)
			pdf.Ln(6)
		}
		pdf.Ln(8)
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

func (s *LinkService) checkLink(link string) string {
	url := s.normalize(link)
	alt := s.switchScheme(url)

	for _, l := range []string{url, alt} {
		if s.tryGet(l) {
			return statusAvailable
		}
	}
	return statusUnavailable
}

func (s *LinkService) normalize(link string) string {
	l := strings.TrimSpace(link)
	if strings.HasPrefix(l, httpPrefix) || strings.HasPrefix(l, httpsPrefix) {
		return l
	}
	return httpsPrefix + l
}

func (s *LinkService) switchScheme(url string) string {
	switch {
	case strings.HasPrefix(url, httpsPrefix):
		return httpPrefix + strings.TrimPrefix(url, httpsPrefix)
	case strings.HasPrefix(url, httpPrefix):
		return httpsPrefix + strings.TrimPrefix(url, httpPrefix)
	default:
		return httpPrefix + url
	}
}

func (s *LinkService) tryGet(url string) bool {
	resp, err := s.client.Get(url)
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	return resp.StatusCode < http.StatusBadRequest
}

func (s *LinkService) startWorkers() {
	for i := 0; i < s.workers; i++ {
		go func() {
			for id := range s.queue {
				s.processJob(id)
			}
		}()
	}
}

func (s *LinkService) processJob(id int) {
	jobs, err := s.storage.GetJobs([]int{id})
	if err != nil || len(jobs) == 0 {
		return
	}

	job := jobs[0]
	if job.Status == domain.StatusProcessed {
		return
	}

	res := make(map[string]string, len(job.Links))
	for _, link := range job.Links {
		res[link] = s.checkLink(link)
	}

	_ = s.storage.ProcessJob(id, res)
}

func (s *LinkService) enqueuePending() {
	for _, id := range s.storage.GetPendingJobs() {
		s.queue <- id
	}
}
