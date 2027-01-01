package web

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gunni1/leipzig-library-media-search/domain"
	"github.com/gunni1/leipzig-library-media-search/watchlist"
	. "github.com/stretchr/testify/assert"
)

func TestArrangeByBranch(t *testing.T) {

	t1_stadt := domain.Media{Title: "Terminator", Branch: "Stadt", IsAvailable: true}
	t2_stadt := domain.Media{Title: "Terminator 2", Branch: "Stadt", IsAvailable: false}
	t1_gohlis := domain.Media{Title: "Terminator", Branch: "Gohlis", IsAvailable: true}
	medias := []domain.Media{t1_stadt, t2_stadt, t1_gohlis}

	result := arrangeByBranch(medias)

	expected := []MediaByBranch{
		{Branch: "Stadt", Media: []domain.Media{t1_stadt, t2_stadt}},
		{Branch: "Gohlis", Media: []domain.Media{t1_gohlis}},
	}

	Equal(t, 2, len(result))
	ElementsMatch(t, result, expected)
}

func TestEncodeBranchName(t *testing.T) {
	Equal(t, 20, encodeBranch("Bibliothek Plagwitz"))
	Equal(t, 0, encodeBranch("Stadtbibliothek"))
	Equal(t, 41, encodeBranch("Bibliothek Gohlis"))
}

func TestSubpagesIncludeIndexNavigation(t *testing.T) {
	store, err := watchlist.NewFileStore(t.TempDir())
	NoError(t, err)
	mux := InitMux(store)

	for _, path := range []string{"/movies.html", "/games.html", "/games-index.html", "/watchlist"} {
		t.Run(path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, path, nil)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			Equal(t, http.StatusOK, rec.Code)
			body := rec.Body.String()
			Contains(t, body, `href="/"`)
			Contains(t, body, "Zurück")
		})
	}
}
