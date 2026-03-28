package lookup

import (
	"context"
	"fmt"

	"github.com/legend/subsonic-go/internal/contracts"
	"github.com/legend/subsonic-go/internal/repo"
)

type MediaLookupAdapter struct {
	mediaFileRepo *repo.MediaFileRepository
}

func NewMediaLookupAdapter(mediaFileRepo *repo.MediaFileRepository) *MediaLookupAdapter {
	return &MediaLookupAdapter{mediaFileRepo: mediaFileRepo}
}

func (a *MediaLookupAdapter) GetMediaInfo(id int64) (*contracts.MediaInfo, error) {
	ctx := context.Background()
	mf, err := a.mediaFileRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("lookup media file: %w", err)
	}
	if mf == nil {
		return nil, nil
	}
	isVideo := mf.MediaType == repo.MediaTypeVideo
	return &contracts.MediaInfo{
		ID:              mf.ID,
		Path:            mf.Path,
		Format:          mf.Format,
		FileSize:        mf.FileSize,
		DurationSeconds: mf.Duration,
		BitRate:         mf.BitRate,
		CoverArtPath:    mf.CoverArtPath,
		Title:           mf.Title,
		Artist:          mf.Artist,
		Width:           mf.Width,
		Height:          mf.Height,
		IsVideo:         isVideo,
	}, nil
}

type CoverArtLookupAdapter struct {
	mediaFileRepo *repo.MediaFileRepository
	albumRepo     *repo.AlbumRepository
	artistRepo    *repo.ArtistRepository
}

func NewCoverArtLookupAdapter(
	mediaFileRepo *repo.MediaFileRepository,
	albumRepo *repo.AlbumRepository,
	artistRepo *repo.ArtistRepository,
) *CoverArtLookupAdapter {
	return &CoverArtLookupAdapter{
		mediaFileRepo: mediaFileRepo,
		albumRepo:     albumRepo,
		artistRepo:    artistRepo,
	}
}

func (a *CoverArtLookupAdapter) GetMediaInfo(id int64) (*contracts.MediaInfo, error) {
	ctx := context.Background()
	mf, err := a.mediaFileRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("lookup media file: %w", err)
	}
	if mf == nil {
		return nil, nil
	}
	isVideo := mf.MediaType == repo.MediaTypeVideo
	return &contracts.MediaInfo{
		ID:              mf.ID,
		Path:            mf.Path,
		Format:          mf.Format,
		FileSize:        mf.FileSize,
		DurationSeconds: mf.Duration,
		BitRate:         mf.BitRate,
		CoverArtPath:    mf.CoverArtPath,
		Title:           mf.Title,
		Artist:          mf.Artist,
		Width:           mf.Width,
		Height:          mf.Height,
		IsVideo:         isVideo,
	}, nil
}

func (a *CoverArtLookupAdapter) GetCoverArtInfo(entityType string, entityID int64) (*contracts.CoverArtInfo, error) {
	ctx := context.Background()

	switch entityType {
	case "mediafile", "":
		mf, err := a.mediaFileRepo.GetByID(ctx, entityID)
		if err != nil {
			return nil, fmt.Errorf("lookup media file: %w", err)
		}
		if mf == nil {
			return nil, nil
		}
		return &contracts.CoverArtInfo{
			ID:           mf.ID,
			CoverArtPath: mf.CoverArtPath,
		}, nil

	case "album":
		if a.albumRepo == nil {
			return nil, nil
		}
		album, err := a.albumRepo.GetByID(ctx, entityID)
		if err != nil {
			return nil, fmt.Errorf("lookup album: %w", err)
		}
		if album == nil {
			return nil, nil
		}
		return &contracts.CoverArtInfo{
			ID:           album.ID,
			CoverArtPath: album.CoverArtPath,
		}, nil

	case "artist":
		if a.artistRepo == nil {
			return nil, nil
		}
		artist, err := a.artistRepo.GetByID(ctx, entityID)
		if err != nil {
			return nil, fmt.Errorf("lookup artist: %w", err)
		}
		if artist == nil {
			return nil, nil
		}
		return &contracts.CoverArtInfo{
			ID:           artist.ID,
			CoverArtPath: artist.CoverArtPath,
		}, nil

	default:
		return nil, fmt.Errorf("unknown entity type: %s", entityType)
	}
}
