package lol

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KnutZuidema/golio/api"
	"github.com/KnutZuidema/golio/internal"
	"github.com/KnutZuidema/golio/internal/mock"
)

func TestChampionMasteryClient_ListByPuuid(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		want    []*ChampionMastery
		doer    internal.Doer
		wantErr error
	}{
		{
			name: "get response",
			want: []*ChampionMastery{},
			doer: mock.NewJSONMockDoer([]*ChampionMastery{}, 200),
		},
		{
			name:    "not found",
			wantErr: api.ErrNotFound,
			doer:    mock.NewStatusMockDoer(http.StatusNotFound),
		},
	}
	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				client := internal.NewClient(api.RegionEuropeWest, "API_KEY", tt.doer, logrus.StandardLogger())
				got, err := (&ChampionMasteryClient{c: client}).ListByPuuid("puuid")
				require.Equal(t, err, tt.wantErr, fmt.Sprintf("want err %v, got %v", tt.wantErr, err))
				if tt.wantErr == nil {
					assert.Equal(t, got, tt.want)
				}
			},
		)
	}
}

func TestChampionMasteryClient_GetByPuuid(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		want    *ChampionMastery
		doer    internal.Doer
		wantErr error
	}{
		{
			name: "get response",
			want: &ChampionMastery{},
			doer: mock.NewJSONMockDoer(&ChampionMastery{}, 200),
		},
		{
			name:    "not found",
			wantErr: api.ErrNotFound,
			doer:    mock.NewStatusMockDoer(http.StatusNotFound),
		},
	}
	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				client := internal.NewClient(api.RegionEuropeWest, "API_KEY", tt.doer, logrus.StandardLogger())
				got, err := (&ChampionMasteryClient{c: client}).GetByPuuid("puuid", "id")
				require.Equal(t, err, tt.wantErr, fmt.Sprintf("want err %v, got %v", tt.wantErr, err))
				if tt.wantErr == nil {
					assert.Equal(t, got, tt.want)
				}
			},
		)
	}
}

func TestChampionMasteryClient_GetTopByPuuid(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		want    []*ChampionMastery
		doer    internal.Doer
		wantErr error
	}{
		{
			name: "get response",
			want: []*ChampionMastery{},
			doer: mock.NewJSONMockDoer([]*ChampionMastery{}, 200),
		},
		{
			name:    "not found",
			wantErr: api.ErrNotFound,
			doer:    mock.NewStatusMockDoer(http.StatusNotFound),
		},
	}
	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				client := internal.NewClient(api.RegionEuropeWest, "API_KEY", tt.doer, logrus.StandardLogger())
				got, err := (&ChampionMasteryClient{c: client}).GetTopByPuuid("puuid", 3)
				require.Equal(t, err, tt.wantErr, fmt.Sprintf("want err %v, got %v", tt.wantErr, err))
				if tt.wantErr == nil {
					assert.Equal(t, got, tt.want)
				}
			},
		)
	}
}

func TestChampionMasteryClient_GetTotalByPuuid(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		want    int
		doer    internal.Doer
		wantErr error
	}{
		{
			name: "get response",
			want: 1,
			doer: mock.NewJSONMockDoer(1, 200),
		},
		{
			name:    "not found",
			wantErr: api.ErrNotFound,
			doer:    mock.NewStatusMockDoer(http.StatusNotFound),
		},
	}
	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				client := internal.NewClient(api.RegionEuropeWest, "API_KEY", tt.doer, logrus.StandardLogger())
				got, err := (&ChampionMasteryClient{c: client}).GetTotalByPuuid("puuid")
				require.Equal(t, err, tt.wantErr, fmt.Sprintf("want err %v, got %v", tt.wantErr, err))
				if tt.wantErr == nil {
					assert.Equal(t, got, tt.want)
				}
			},
		)
	}
}

func jsonBodyDoer(body string) *mock.Doer {
	return &mock.Doer{
		Custom: func(_ *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(body)),
			}, nil
		},
	}
}

func TestChampionMasteryClient_ListByPuuid_Request(t *testing.T) {
	t.Parallel()
	const wireJSON = `[{
		"puuid": "puuid-1",
		"championId": 103,
		"championLevel": 7,
		"championPoints": 150000,
		"lastPlayTime": 1700000000000,
		"championPointsSinceLastLevel": 128400,
		"championPointsUntilNextLevel": 0,
		"chestGranted": true,
		"tokensEarned": 0
	}]`
	tests := []struct {
		name    string
		want    []*ChampionMastery
		doer    internal.Doer
		wantErr error
	}{
		{
			name: "get response",
			want: []*ChampionMastery{{
				Puuid:                        "puuid-1",
				ChampionID:                   103,
				ChampionLevel:                7,
				ChampionPoints:               150000,
				LastPlayTime:                 1700000000000,
				ChampionPointsSinceLastLevel: 128400,
				ChampionPointsUntilNextLevel: 0,
				ChestGranted:                 true,
				TokensEarned:                 0,
			}},
			doer: jsonBodyDoer(wireJSON),
		},
		{
			name:    "not found",
			wantErr: api.ErrNotFound,
			doer:    mock.NewStatusMockDoer(http.StatusNotFound),
		},
	}
	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				recorder := mock.NewRecordingDoer(tt.doer)
				client := internal.NewClient(api.RegionEuropeWest, "API_KEY", recorder, logrus.StandardLogger())
				got, err := (&ChampionMasteryClient{c: client}).ListByPuuid("puuid-1")
				require.Equal(t, err, tt.wantErr, fmt.Sprintf("want err %v, got %v", tt.wantErr, err))
				if tt.wantErr == nil {
					assert.Equal(t, tt.want, got)
				}
				req, ok := recorder.LastRequest()
				require.True(t, ok)
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "euw1.api.riotgames.com", req.URL.Host)
				assert.Equal(t, "/lol/champion-mastery/v4/champion-masteries/by-puuid/puuid-1", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				assert.Equal(t, "API_KEY", req.Header.Get("X-Riot-Token"))
			},
		)
	}
}

func TestChampionMasteryClient_GetTopByPuuid_Request(t *testing.T) {
	t.Parallel()
	const wireJSON = `[{
		"puuid": "puuid-1",
		"championId": 103,
		"championLevel": 7,
		"championPoints": 150000,
		"lastPlayTime": 1700000000000,
		"championPointsSinceLastLevel": 128400,
		"championPointsUntilNextLevel": 0,
		"chestGranted": true,
		"tokensEarned": 0
	}]`
	want := []*ChampionMastery{{
		Puuid:                        "puuid-1",
		ChampionID:                   103,
		ChampionLevel:                7,
		ChampionPoints:               150000,
		LastPlayTime:                 1700000000000,
		ChampionPointsSinceLastLevel: 128400,
		ChampionPointsUntilNextLevel: 0,
		ChestGranted:                 true,
		TokensEarned:                 0,
	}}
	tests := []struct {
		name      string
		count     int
		wantQuery string
		want      []*ChampionMastery
		doer      internal.Doer
		wantErr   error
	}{
		{
			name:      "with positive count",
			count:     5,
			wantQuery: "count=5",
			want:      want,
			doer:      jsonBodyDoer(wireJSON),
		},
		{
			name:      "not found",
			count:     3,
			wantQuery: "count=3",
			wantErr:   api.ErrNotFound,
			doer:      mock.NewStatusMockDoer(http.StatusNotFound),
		},
	}
	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				recorder := mock.NewRecordingDoer(tt.doer)
				client := internal.NewClient(api.RegionEuropeWest, "API_KEY", recorder, logrus.StandardLogger())
				got, err := (&ChampionMasteryClient{c: client}).GetTopByPuuid("puuid-1", tt.count)
				require.Equal(t, err, tt.wantErr, fmt.Sprintf("want err %v, got %v", tt.wantErr, err))
				if tt.wantErr == nil {
					assert.Equal(t, tt.want, got)
				}
				req, ok := recorder.LastRequest()
				require.True(t, ok)
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "euw1.api.riotgames.com", req.URL.Host)
				assert.Equal(t, "/lol/champion-mastery/v4/champion-masteries/by-puuid/puuid-1/top", req.URL.Path)
				assert.Equal(t, tt.wantQuery, req.URL.RawQuery)
				assert.Equal(t, "API_KEY", req.Header.Get("X-Riot-Token"))
			},
		)
	}
}

func TestChampionMasteryClient_GetByPuuid_Request(t *testing.T) {
	t.Parallel()
	const wireJSON = `{
		"puuid": "puuid-1",
		"championId": 103,
		"championLevel": 7,
		"championPoints": 150000,
		"lastPlayTime": 1700000000000,
		"championPointsSinceLastLevel": 128400,
		"championPointsUntilNextLevel": 0,
		"chestGranted": true,
		"tokensEarned": 0
	}`
	tests := []struct {
		name    string
		want    *ChampionMastery
		doer    internal.Doer
		wantErr error
	}{
		{
			name: "get response",
			want: &ChampionMastery{
				Puuid:                        "puuid-1",
				ChampionID:                   103,
				ChampionLevel:                7,
				ChampionPoints:               150000,
				LastPlayTime:                 1700000000000,
				ChampionPointsSinceLastLevel: 128400,
				ChampionPointsUntilNextLevel: 0,
				ChestGranted:                 true,
				TokensEarned:                 0,
			},
			doer: jsonBodyDoer(wireJSON),
		},
		{
			name:    "not found",
			wantErr: api.ErrNotFound,
			doer:    mock.NewStatusMockDoer(http.StatusNotFound),
		},
	}
	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				recorder := mock.NewRecordingDoer(tt.doer)
				client := internal.NewClient(api.RegionEuropeWest, "API_KEY", recorder, logrus.StandardLogger())
				got, err := (&ChampionMasteryClient{c: client}).GetByPuuid("puuid-1", "103")
				require.Equal(t, err, tt.wantErr, fmt.Sprintf("want err %v, got %v", tt.wantErr, err))
				if tt.wantErr == nil {
					assert.Equal(t, tt.want, got)
				}
				req, ok := recorder.LastRequest()
				require.True(t, ok)
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "euw1.api.riotgames.com", req.URL.Host)
				assert.Equal(t,
					"/lol/champion-mastery/v4/champion-masteries/by-puuid/puuid-1/by-champion/103", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				assert.Equal(t, "API_KEY", req.Header.Get("X-Riot-Token"))
			},
		)
	}
}

func TestChampionMasteryClient_GetTotalByPuuid_Request(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		want    int
		doer    internal.Doer
		wantErr error
	}{
		{
			name: "get response",
			want: 312,
			doer: jsonBodyDoer("312"),
		},
		{
			name:    "not found",
			wantErr: api.ErrNotFound,
			doer:    mock.NewStatusMockDoer(http.StatusNotFound),
		},
	}
	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				recorder := mock.NewRecordingDoer(tt.doer)
				client := internal.NewClient(api.RegionEuropeWest, "API_KEY", recorder, logrus.StandardLogger())
				got, err := (&ChampionMasteryClient{c: client}).GetTotalByPuuid("puuid-1")
				require.Equal(t, err, tt.wantErr, fmt.Sprintf("want err %v, got %v", tt.wantErr, err))
				if tt.wantErr == nil {
					assert.Equal(t, tt.want, got)
				}
				req, ok := recorder.LastRequest()
				require.True(t, ok)
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "euw1.api.riotgames.com", req.URL.Host)
				assert.Equal(t, "/lol/champion-mastery/v4/scores/by-puuid/puuid-1", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				assert.Equal(t, "API_KEY", req.Header.Get("X-Riot-Token"))
			},
		)
	}
}
