package llmctx

import "context"

type RouteMode string

const (
	ModeDeterministic RouteMode = "deterministic"
	ModeHybrid        RouteMode = "hybrid"
)

type CandidateScore struct {
	Name  string
	Score float64
}

type RouteResult struct {
	Primary    string
	Secondary  string
	Confidence float64
	Mode       RouteMode
	Reasons    []string
	Candidates []CandidateScore
}

type QueryOptions struct {
	Repo  string
	Limit int
}

type GraphResult struct {
	Files []string
}

type GraphProvider interface {
	Query(ctx context.Context, search string, opts QueryOptions) (GraphResult, error)
}

type FileRef struct {
	Path            string
	Tier            int
	Source          string
	Priority        int
	EstimatedTokens int
}

type RetrieveOptions struct {
	IncludeTests bool
	Repo         string
	Limit        int
}

type Budget struct {
	MaxTokens      int
	MaxFiles       int
	AllowSummaries bool
	StrictTier1    bool
}

type ContextPlan struct {
	Included       []FileRef
	Summarized     []FileRef
	Excluded       []FileRef
	EstimatedTotal int
}
