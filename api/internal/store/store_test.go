package store

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"tuvi/internal/core/ansao"
	"tuvi/internal/core/canon"
	"tuvi/internal/core/chart"
)

func TestMemoryChartRepositoryUpsertGetListDelete(t *testing.T) {
	ctx := context.Background()
	repo := NewMemoryChartRepository()
	input := ChartInput{
		UserID:     "",
		Label:      "sample",
		Subject:    ansao.SubjectFromLunar(15, 6, 1990, false, 12, true),
		Convention: canon.ConventionID("cohoc_vn_reference"),
		BuildHash:  "hash-a",
	}

	created, isCreated, err := repo.UpsertChart(ctx, input)
	require.NoError(t, err)
	require.True(t, isCreated)
	require.Equal(t, "hash-a", created.ID)
	require.Equal(t, input.Subject, created.Subject)

	duplicate, isCreated, err := repo.UpsertChart(ctx, input)
	require.NoError(t, err)
	require.False(t, isCreated)
	require.Equal(t, created.ID, duplicate.ID)
	require.Equal(t, created.CreatedAt, duplicate.CreatedAt)

	second, isCreated, err := repo.UpsertChart(ctx, ChartInput{
		UserID:     "",
		Label:      "sample-b",
		Subject:    ansao.SubjectFromSolar(22, 5, 1985, 3, 0, false),
		Convention: canon.ConventionID("cohoc_vn_reference"),
		BuildHash:  "hash-b",
	})
	require.NoError(t, err)
	require.True(t, isCreated)

	fetched, ok, err := repo.GetChart(ctx, created.ID, "")
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, created.ID, fetched.ID)
	require.Equal(t, input.Subject, fetched.Subject)

	list, err := repo.ListCharts(ctx, ChartListQuery{})
	require.NoError(t, err)
	require.Len(t, list.Records, 2)
	require.Nil(t, list.NextCursor)
	require.Equal(t, created.ID, list.Records[0].ID)
	require.Equal(t, second.ID, list.Records[1].ID)

	firstPage, err := repo.ListCharts(ctx, ChartListQuery{Limit: 1})
	require.NoError(t, err)
	require.Len(t, firstPage.Records, 1)
	require.NotNil(t, firstPage.NextCursor)
	require.Equal(t, created.ID, firstPage.Records[0].ID)
	secondPage, err := repo.ListCharts(ctx, ChartListQuery{
		Limit:              1,
		AfterCreatedAt:     firstPage.NextCursor.CreatedAt,
		AfterRepositoryKey: firstPage.NextCursor.RepositoryKey,
	})
	require.NoError(t, err)
	require.Len(t, secondPage.Records, 1)
	require.Nil(t, secondPage.NextCursor)
	require.Equal(t, second.ID, secondPage.Records[0].ID)

	deleted, err := repo.DeleteChart(ctx, created.ID)
	require.NoError(t, err)
	require.True(t, deleted)
	_, ok, err = repo.GetChart(ctx, created.ID, "")
	require.NoError(t, err)
	require.False(t, ok)
	deleted, err = repo.DeleteChart(ctx, created.ID)
	require.NoError(t, err)
	require.False(t, deleted)
}

func TestMemoryChartRepositoryDedupeIncludesUserID(t *testing.T) {
	ctx := context.Background()
	repo := NewMemoryChartRepository()
	subject := ansao.SubjectFromLunar(15, 6, 1990, false, 12, true)
	first, created, err := repo.UpsertChart(ctx, ChartInput{
		UserID:     "user-a",
		Subject:    subject,
		Convention: canon.ConventionID("cohoc_vn_reference"),
		BuildHash:  "same-hash",
	})
	require.NoError(t, err)
	require.True(t, created)
	second, created, err := repo.UpsertChart(ctx, ChartInput{
		UserID:     "user-b",
		Subject:    subject,
		Convention: canon.ConventionID("cohoc_vn_reference"),
		BuildHash:  "same-hash",
	})
	require.NoError(t, err)
	require.True(t, created)
	require.NotEqual(t, first.RepositoryKey, second.RepositoryKey)
	require.Equal(t, first.ID, second.ID, "public chart id stays content-addressed by build_hash")
}

func TestNatalCacheGetPutAndEvictLRU(t *testing.T) {
	cache := NewNatalCache(2)
	a := &chart.NatalChart{}
	b := &chart.NatalChart{}
	c := &chart.NatalChart{}

	require.False(t, cache.Put("", a))
	require.True(t, cache.Put("a", a))
	require.True(t, cache.Put("b", b))
	got, ok := cache.Get("a")
	require.True(t, ok)
	require.Same(t, a, got)

	require.True(t, cache.Put("c", c))
	_, ok = cache.Get("b")
	require.False(t, ok, "b should be evicted because a was recently read")
	got, ok = cache.Get("a")
	require.True(t, ok)
	require.Same(t, a, got)
	got, ok = cache.Get("c")
	require.True(t, ok)
	require.Same(t, c, got)
}

func TestNatalCacheZeroCapacityDisablesStorage(t *testing.T) {
	cache := NewNatalCache(0)
	require.False(t, cache.Put("a", &chart.NatalChart{}))
	_, ok := cache.Get("a")
	require.False(t, ok)
}
