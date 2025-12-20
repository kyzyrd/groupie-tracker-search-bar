package service

import (
	"sort"

	"groupie-tracker/internal/filters"
	"groupie-tracker/internal/models"
)

//--------------------------------------------------------------------------------------|

func (r *Refresher) ComputeBounds(bands []*models.Band) models.PageData {
	if len(bands) == 0 {
		return models.PageData{}
	}

	locMap := make(map[string]bool)
	maxMem := 0
	minC, maxC := bands[0].CreationDate, bands[0].CreationDate
	minA, maxA := filters.ParseYear(bands[0].FirstAlbum), filters.ParseYear(bands[0].FirstAlbum)

	for _, b := range bands {
		if b.CreationDate < minC {
			minC = b.CreationDate
		}
		if b.CreationDate > maxC {
			maxC = b.CreationDate
		}

		aYear := filters.ParseYear(b.FirstAlbum)
		if aYear > 0 {
			if aYear < minA || minA == 0 {
				minA = aYear
			}
			if aYear > maxA {
				maxA = aYear
			}
		}

		if len(b.Members) > maxMem {
			maxMem = len(b.Members)
		}
		for _, loc := range b.Locations {
			locMap[loc] = true
		}
	}

	mOpts := make([]int, maxMem)
	for i := 0; i < maxMem; i++ {
		mOpts[i] = i + 1
	}

	locOpts := make([]string, 0, len(locMap))
	for loc := range locMap {
		locOpts = append(locOpts, loc)
	}
	sort.Strings(locOpts)

	return models.PageData{
		MinCreationDate: minC, MaxCreationDate: maxC,
		MinAlbumDate: minA, MaxAlbumDate: maxA,
		MemberOptions:   mOpts,
		LocationOptions: locOpts,
	}
}
