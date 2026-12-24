package anilist

import (
	"context"
	"seanime/internal/util"
	"seanime/internal/util/limiter"
	"testing"
	"time"

	"github.com/davecgh/go-spew/spew"
	"github.com/gqlgo/gqlgenc/clientv2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBaseAnime_FetchMediaTree_BaseAnime(t *testing.T) {
	anilistClient := NewTestAnilistClient()
	lim := limiter.NewAnilistLimiter()
	completeAnimeCache := NewCompleteAnimeCache()

	tests := []struct {
		name    string
		mediaId int
		edgeIds []int
	}{
		{
			name:    "Bungo Stray Dogs",
			mediaId: 103223,
			edgeIds: []int{
				21311,  // BSD1
				21679,  // BSD2
				103223, // BSD3
				141249, // BSD4
				163263, // BSD5
			},
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			mediaF, err := anilistClient.CompleteAnimeByID(context.Background(), &tt.mediaId)

			if assert.NoError(t, err) {

				media := mediaF.GetMedia()

				tree := NewCompleteAnimeRelationTree()

				err = media.FetchMediaTree(
					FetchMediaTreeAll,
					anilistClient,
					lim,
					tree,
					completeAnimeCache,
				)

				if assert.NoError(t, err) {

					for _, treeId := range tt.edgeIds {
						a, found := tree.Get(treeId)
						assert.Truef(t, found, "expected tree to contain %d", treeId)
						util.Spew(a.GetTitleSafe())
					}

				}

			}
		})

	}

}

func TestBaseAnime_FetchMediaTree_BaseAnimeLive(t *testing.T) {
	anilistClient := newLiveAnilistClient(t)
	lim := limiter.NewAnilistLimiter()
	completeAnimeCache := NewCompleteAnimeCache()
	mediaID := 21355
	edgeIDs := []int{21355, 108632, 119661, 163134}

	mediaF, err := anilistClient.CompleteAnimeByID(context.Background(), &mediaID)
	if !assert.NoError(t, err) {
		return
	}

	media := mediaF.GetMedia()
	tree := NewCompleteAnimeRelationTree()

	err = media.FetchMediaTree(
		FetchMediaTreeAll,
		anilistClient,
		lim,
		tree,
		completeAnimeCache,
	)
	if !assert.NoError(t, err) {
		return
	}

	for _, treeID := range edgeIDs {
		a, found := tree.Get(treeID)
		assert.Truef(t, found, "expected tree to contain %d", treeID)
		spew.Dump(a.GetTitleSafe())
	}
}

type mediaTreeClient struct {
	AnilistClient
	media map[int]*CompleteAnime
}

func (c mediaTreeClient) CompleteAnimeByID(_ context.Context, id *int, _ ...clientv2.RequestInterceptor) (*CompleteAnimeByID, error) {
	return &CompleteAnimeByID{Media: c.media[*id]}, nil
}

func TestFetchMediaTreeWaitsForEveryRelation(t *testing.T) {
	// 1 is the prequel of 2, which is the prequel of 3, and so on.
	const count = 5
	client := mediaTreeClient{media: make(map[int]*CompleteAnime)}
	for id := 1; id <= count; id++ {
		var edges []*CompleteAnime_Relations_Edges
		for related, relation := range map[int]MediaRelation{id - 1: MediaRelationPrequel, id + 1: MediaRelationSequel} {
			if related < 1 || related > count {
				continue
			}
			edges = append(edges, &CompleteAnime_Relations_Edges{
				RelationType: &relation,
				Node:         &BaseAnime{ID: related, Status: new(MediaStatusFinished), Format: new(MediaFormatTv)},
			})
		}
		client.media[id] = &CompleteAnime{ID: id, Relations: &CompleteAnime_Relations{Edges: edges}}
	}

	tree := NewCompleteAnimeRelationTree()
	err := client.media[3].FetchMediaTree(FetchMediaTreeAll, client, limiter.NewLimiter(time.Millisecond, 100), tree, NewCompleteAnimeCache())
	require.NoError(t, err)
	for id := 1; id <= count; id++ {
		require.True(t, tree.Has(id), "media %d is missing", id)
	}
}
