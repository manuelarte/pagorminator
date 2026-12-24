package pagorminator

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/manuelarte/pagorminator/cursorpagination"
	"github.com/manuelarte/pagorminator/internal"
	"github.com/manuelarte/pagorminator/pagepagination"
	"github.com/manuelarte/pagorminator/pageshared"
)

func TestNoWhere(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		toMigrate     []*TestStruct
		pageRequest   *pagepagination.Pagination
		wantPage      *wantPagePagination
		cursorRequest *cursorpagination.Pagination
		wantCursor    *wantCursorPagination
	}{
		"UnPaged one item": {
			toMigrate: []*TestStruct{
				{Code: "1"},
			},
			pageRequest: pagepagination.UnPaged(),
			wantPage: &wantPagePagination{
				page:             0,
				size:             0,
				totalElements:    1,
				totalElementsSet: true,
			},
			cursorRequest: cursorpagination.UnPaged(),
			wantCursor: &wantCursorPagination{
				size:             0,
				cursors:          nil,
				totalElements:    1,
				totalElementsSet: true,
			},
		},
		"UnPaged several items": {
			toMigrate: []*TestStruct{
				{Code: "1", Price: 1}, {Code: "2", Price: 2},
			},
			pageRequest: pagepagination.UnPaged(),
			wantPage: &wantPagePagination{
				page:             0,
				size:             0,
				totalElements:    2,
				totalElementsSet: true,
			},
			cursorRequest: cursorpagination.UnPaged(),
			wantCursor: &wantCursorPagination{
				size:             0,
				cursors:          nil,
				totalElements:    2,
				totalElementsSet: true,
			},
		},
		"Page 0/1, size 1": {
			toMigrate: []*TestStruct{
				{Code: "1", Price: 1}, {Code: "2", Price: 2},
			},
			pageRequest: pagepagination.Must(0, 1),
			wantPage: &wantPagePagination{
				page:             0,
				size:             1,
				totalElements:    2,
				totalElementsSet: true,
			},
			cursorRequest: cursorpagination.Must(1, cursorpagination.Asc("id", nil)),
			wantCursor: &wantCursorPagination{
				size:             1,
				cursors:          []cursorpagination.Cursor{cursorpagination.Asc("id", nil)},
				totalElements:    2,
				totalElementsSet: true,
			},
		},
		"Page 1/1, size 1": {
			toMigrate: []*TestStruct{
				{Code: "1", Price: 1}, {Code: "2", Price: 2},
			},
			pageRequest: pagepagination.Must(1, 1),
			wantPage: &wantPagePagination{
				page:             1,
				size:             1,
				totalElements:    2,
				totalElementsSet: true,
			},
			cursorRequest: cursorpagination.Must(1, cursorpagination.Asc("id", 1)),
			wantCursor: &wantCursorPagination{
				size:             1,
				cursors:          []cursorpagination.Cursor{cursorpagination.Asc("id", 1)},
				totalElements:    2,
				totalElementsSet: true,
			},
		},
		"Page 0/0, Size 2": {
			toMigrate: []*TestStruct{
				{Code: "1", Price: 1}, {Code: "2", Price: 2},
			},
			pageRequest: pagepagination.Must(0, 2),
			wantPage: &wantPagePagination{
				page:             0,
				size:             2,
				totalElements:    2,
				totalElementsSet: true,
			},
			cursorRequest: cursorpagination.Must(2, cursorpagination.Asc("id", nil)),
			wantCursor: &wantCursorPagination{
				size:             2,
				cursors:          []cursorpagination.Cursor{cursorpagination.Asc("id", nil)},
				totalElements:    2,
				totalElementsSet: true,
			},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			db := setupDB(t)

			txCreate := db.CreateInBatches(&test.toMigrate, len(test.toMigrate))
			if txCreate.Error != nil {
				t.Fatal(txCreate.Error)
			}

			db.Clauses(test.pageRequest).Find(&[]*TestStruct{})

			comparePaginations(t, test.pageRequest, test.wantPage)

			db.Clauses(test.cursorRequest).Find(&[]*TestStruct{})

			comparePaginations(t, test.cursorRequest, test.wantCursor)
		})
	}
}

func TestSortNoWhere(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		toMigrate     []*TestStruct
		pageRequest   *pagepagination.Pagination
		wantPage      *wantPagePagination
		cursorRequest *cursorpagination.Pagination
		wantCursor    *wantCursorPagination
		wantResult    []*TestStruct
	}{
		"Page 1/1, size 1, sort by id asc": {
			toMigrate: []*TestStruct{
				{Model: gorm.Model{ID: 1}, Code: "1", Price: 1}, {Model: gorm.Model{ID: 2}, Code: "2", Price: 2},
			},
			pageRequest: pagepagination.Must(1, 1, pageshared.Asc("id")),
			wantPage: &wantPagePagination{
				page:             1,
				size:             1,
				sort:             []pageshared.Order{pageshared.Asc("id")},
				totalElements:    2,
				totalElementsSet: true,
			},
			cursorRequest: cursorpagination.Must(1, cursorpagination.Asc("id", 1)),
			wantCursor: &wantCursorPagination{
				size:             1,
				cursors:          []cursorpagination.Cursor{cursorpagination.Asc("id", 1)},
				totalElements:    2,
				totalElementsSet: true,
			},
			wantResult: []*TestStruct{
				{Model: gorm.Model{ID: 2}, Code: "2", Price: 2},
			},
		},
		"Page 1/1, size 1, sort by id desc": {
			toMigrate: []*TestStruct{
				{Code: "1", Price: 1}, {Code: "2", Price: 2},
			},
			pageRequest: pagepagination.Must(1, 1, pageshared.Desc("id")),
			wantPage: &wantPagePagination{
				page:             1,
				size:             1,
				sort:             []pageshared.Order{pageshared.Desc("id")},
				totalElements:    2,
				totalElementsSet: true,
			},
			cursorRequest: cursorpagination.Must(1, cursorpagination.Desc("id", 2)),
			wantCursor: &wantCursorPagination{
				size:             1,
				cursors:          []cursorpagination.Cursor{cursorpagination.Desc("id", 2)},
				totalElements:    2,
				totalElementsSet: true,
			},
			wantResult: []*TestStruct{
				{Model: gorm.Model{ID: 1}, Code: "1", Price: 1},
			},
		},
		"Page 0/0, size 5, sort by code asc, and price desc": {
			toMigrate: []*TestStruct{
				{Model: gorm.Model{ID: 1}, Code: "1", Price: 1},
				{Model: gorm.Model{ID: 2}, Code: "2", Price: 2},
				{Model: gorm.Model{ID: 11}, Code: "1", Price: 11},
			},
			pageRequest: pagepagination.Must(0, 5, pageshared.Asc("code"), pageshared.Desc("price")),
			wantPage: &wantPagePagination{
				page:             0,
				size:             5,
				sort:             []pageshared.Order{pageshared.Asc("code"), pageshared.Desc("price")},
				totalElements:    3,
				totalElementsSet: true,
			},
			cursorRequest: cursorpagination.Must(5, cursorpagination.Asc("code", nil), cursorpagination.Desc("price", nil)),
			wantCursor: &wantCursorPagination{
				size:             5,
				cursors:          []cursorpagination.Cursor{cursorpagination.Asc("code", nil), cursorpagination.Desc("price", nil)},
				totalElements:    3,
				totalElementsSet: true,
			},
			wantResult: []*TestStruct{
				{Model: gorm.Model{ID: 11}, Code: "1", Price: 11},
				{Model: gorm.Model{ID: 1}, Code: "1", Price: 1},
				{Model: gorm.Model{ID: 2}, Code: "2", Price: 2},
			},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			db := setupDB(t)

			txCreate := db.CreateInBatches(&test.toMigrate, len(test.toMigrate))
			if txCreate.Error != nil {
				t.Fatal(txCreate.Error)
			}

			{
				var gotResult []*TestStruct
				if tx := db.Clauses(test.pageRequest).Find(&gotResult); tx.Error != nil {
					t.Fatal(tx.Error)
				}

				comparePaginations(t, test.pageRequest, test.wantPage)
				compareTestStructs(t, gotResult, test.wantResult)
			}
			{
				var gotResult []*TestStruct
				if tx := db.Clauses(test.cursorRequest).Find(&gotResult); tx.Error != nil {
					t.Fatal(tx.Error)
				}

				comparePaginations(t, test.cursorRequest, test.wantCursor)
				compareTestStructs(t, gotResult, test.wantResult)
			}
		})
	}
}

func TestWhere(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		toMigrate     []*TestStruct
		where         string
		pageRequest   *pagepagination.Pagination
		wantPage      *wantPagePagination
		cursorRequest *cursorpagination.Pagination
		wantCursor    *wantCursorPagination
	}{
		"UnPaged one item, not filtered": {
			toMigrate: []*TestStruct{
				{Code: "1", Price: 1},
			},
			where:       "price < 100",
			pageRequest: pagepagination.UnPaged(),
			wantPage: &wantPagePagination{
				page:             0,
				size:             0,
				totalElements:    1,
				totalElementsSet: true,
			},
			cursorRequest: cursorpagination.UnPaged(),
			wantCursor: &wantCursorPagination{
				size:             0,
				cursors:          nil,
				totalElements:    1,
				totalElementsSet: true,
			},
		},
		"UnPaged one item, filtered out": {
			toMigrate: []*TestStruct{
				{Code: "1", Price: 1},
			},
			where:       "price > 100",
			pageRequest: pagepagination.UnPaged(),
			wantPage: &wantPagePagination{
				page:             0,
				size:             0,
				totalElements:    0,
				totalElementsSet: true,
			},
			cursorRequest: cursorpagination.UnPaged(),
			wantCursor: &wantCursorPagination{
				size:             0,
				cursors:          nil,
				totalElements:    0,
				totalElementsSet: true,
			},
		},
		"UnPaged two items, one filtered out": {
			toMigrate: []*TestStruct{
				{Code: "1", Price: 1}, {Code: "100", Price: 100},
			},
			where:       "price > 50",
			pageRequest: pagepagination.UnPaged(),
			wantPage: &wantPagePagination{
				page:             0,
				size:             0,
				totalElements:    1,
				totalElementsSet: true,
			},
			cursorRequest: cursorpagination.UnPaged(),
			wantCursor: &wantCursorPagination{
				size:             0,
				cursors:          nil,
				totalElements:    1,
				totalElementsSet: true,
			},
		},
		"Page 0/2, size 1, two filtered out": {
			toMigrate: []*TestStruct{
				{Code: "1", Price: 1},
				{Code: "2", Price: 2},
				{Code: "3", Price: 100},
				{Code: "4", Price: 200},
			},
			where:       "price > 50",
			pageRequest: pagepagination.Must(0, 1),
			wantPage: &wantPagePagination{
				page:             0,
				size:             1,
				totalElements:    2,
				totalElementsSet: true,
			},
			cursorRequest: cursorpagination.Must(1, cursorpagination.Asc("id", nil)),
			wantCursor: &wantCursorPagination{
				size:             1,
				cursors:          []cursorpagination.Cursor{cursorpagination.Asc("id", nil)},
				totalElements:    2,
				totalElementsSet: true,
			},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			db := setupDB(t)

			if txCreate := db.CreateInBatches(&test.toMigrate, len(test.toMigrate)); txCreate.Error != nil {
				t.Fatal(txCreate.Error)
			}

			{
				if tx := db.Clauses(test.pageRequest).Where(test.where).Find(&[]*TestStruct{}); tx.Error != nil {
					t.Fatal(tx.Error)
				}

				comparePaginations(t, test.pageRequest, test.wantPage)
			}
			{
				if tx := db.Clauses(test.cursorRequest).Where(test.where).Find(&[]*TestStruct{}); tx.Error != nil {
					t.Fatal(tx.Error)
				}

				comparePaginations(t, test.cursorRequest, test.wantCursor)
			}
		})
	}
}

func TestSortWhere(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		toMigrate     []*TestStruct
		where         string
		pageRequest   *pagepagination.Pagination
		wantPage      *wantPagePagination
		cursorRequest *cursorpagination.Pagination
		wantCursor    *wantCursorPagination
		wantResult    []*TestStruct
	}{
		"Page 0/1, size 1, two items filtered out, sort by price asc": {
			toMigrate: []*TestStruct{
				{Model: gorm.Model{ID: 1}, Code: "1", Price: 1},
				{Model: gorm.Model{ID: 2}, Code: "2", Price: 2},
				{Model: gorm.Model{ID: 3}, Code: "3", Price: 100},
				{Model: gorm.Model{ID: 4}, Code: "4", Price: 200},
			},
			where:       "price > 50",
			pageRequest: pagepagination.Must(0, 1, pageshared.Asc("price")),
			wantPage: &wantPagePagination{
				page:             0,
				size:             1,
				sort:             []pageshared.Order{pageshared.Asc("price")},
				totalElements:    2,
				totalElementsSet: true,
			},
			cursorRequest: cursorpagination.Must(1, cursorpagination.Asc("price", nil)),
			wantCursor: &wantCursorPagination{
				size:             1,
				cursors:          []cursorpagination.Cursor{cursorpagination.Asc("price", nil)},
				totalElements:    2,
				totalElementsSet: true,
			},
			wantResult: []*TestStruct{
				{Model: gorm.Model{ID: 3}, Code: "3", Price: 100},
			},
		},
		"Page 0/1, size 1, two items filtered out, sort by price desc": {
			toMigrate: []*TestStruct{
				{Model: gorm.Model{ID: 1}, Code: "1", Price: 1},
				{Model: gorm.Model{ID: 2}, Code: "2", Price: 2},
				{Model: gorm.Model{ID: 3}, Code: "3", Price: 100},
				{Model: gorm.Model{ID: 4}, Code: "4", Price: 200},
			},
			where:       "price > 50",
			pageRequest: pagepagination.Must(0, 1, pageshared.Desc("price")),
			wantPage: &wantPagePagination{
				page:             0,
				size:             1,
				sort:             []pageshared.Order{pageshared.Desc("price")},
				totalElements:    2,
				totalElementsSet: true,
			},
			cursorRequest: cursorpagination.Must(1, cursorpagination.Desc("price", nil)),
			wantCursor: &wantCursorPagination{
				size:             1,
				cursors:          []cursorpagination.Cursor{cursorpagination.Desc("price", nil)},
				totalElements:    2,
				totalElementsSet: true,
			},
			wantResult: []*TestStruct{
				{Model: gorm.Model{ID: 4}, Code: "4", Price: 200},
			},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			db := setupDB(t)

			if txCreate := db.CreateInBatches(&test.toMigrate, len(test.toMigrate)); txCreate.Error != nil {
				t.Fatalf("error creating products: %v", txCreate.Error)
			}

			{
				var gotResult []*TestStruct

				if tx := db.Clauses(test.pageRequest).Where(test.where).Find(&gotResult); tx.Error != nil {
					t.Fatalf("error querying products: %v", tx.Error)
				}

				comparePaginations(t, test.pageRequest, test.wantPage)
				compareTestStructs(t, gotResult, test.wantResult)
			}
			{
				var gotResult []*TestStruct

				if tx := db.Clauses(test.cursorRequest).Where(test.where).Find(&gotResult); tx.Error != nil {
					t.Fatalf("error querying products: %v", tx.Error)
				}

				comparePaginations(t, test.cursorRequest, test.wantCursor)
				compareTestStructs(t, gotResult, test.wantResult)
			}
		})
	}
}

func TestWithPreload(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		toMigrate     []*TestProduct
		pageRequest   *pagepagination.Pagination
		wantPage      *wantPagePagination
		cursorRequest *cursorpagination.Pagination
		wantCursor    *wantCursorPagination
	}{
		"UnPaged one item, not filtered": {
			toMigrate: []*TestProduct{
				{Code: "1", Price: TestPrice{Amount: 1, Currency: "EUR"}},
			},
			pageRequest: pagepagination.UnPaged(),
			wantPage: &wantPagePagination{
				page:             0,
				size:             0,
				totalElements:    1,
				totalElementsSet: true,
			},
			cursorRequest: cursorpagination.UnPaged(),
			wantCursor: &wantCursorPagination{
				size:             0,
				cursors:          nil,
				totalElements:    1,
				totalElementsSet: true,
			},
		},
		"Page 0, size 1, 1/2 items": {
			toMigrate: []*TestProduct{
				{Code: "1", Price: TestPrice{Amount: 1, Currency: "EUR"}},
				{Code: "2", Price: TestPrice{Amount: 2, Currency: "EUR"}},
			},
			pageRequest: pagepagination.Must(0, 1),
			wantPage: &wantPagePagination{
				page:             0,
				size:             1,
				totalElements:    2,
				totalElementsSet: true,
			},
			cursorRequest: cursorpagination.Must(1, cursorpagination.Asc("id", nil)),
			wantCursor: &wantCursorPagination{
				size:             1,
				cursors:          []cursorpagination.Cursor{cursorpagination.Asc("id", nil)},
				totalElements:    2,
				totalElementsSet: true,
			},
		},
		"Page 1/1, size 1": {
			toMigrate: []*TestProduct{
				{Code: "1", Price: TestPrice{Amount: 1, Currency: "EUR"}},
				{Code: "2", Price: TestPrice{Amount: 2, Currency: "EUR"}},
			},
			pageRequest: pagepagination.Must(1, 1),
			wantPage: &wantPagePagination{
				page:             1,
				size:             1,
				totalElements:    2,
				totalElementsSet: true,
			},
			cursorRequest: cursorpagination.Must(1, cursorpagination.Asc("id", nil)),
			wantCursor: &wantCursorPagination{
				size:             1,
				cursors:          []cursorpagination.Cursor{cursorpagination.Asc("id", nil)},
				totalElements:    2,
				totalElementsSet: true,
			},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			db := setupDB(t)

			if txCreate := db.CreateInBatches(&test.toMigrate, len(test.toMigrate)); txCreate.Error != nil {
				t.Fatalf("error creating products: %v", txCreate.Error)
			}

			{
				if tx := db.Clauses(test.pageRequest).Preload("Price").Find(&[]*TestProduct{}); tx.Error != nil {
					t.Fatalf("error querying products: %v", tx.Error)
				}

				comparePaginations(t, test.pageRequest, test.wantPage)
			}
			{
				if tx := db.Clauses(test.cursorRequest).Preload("Price").Find(&[]*TestProduct{}); tx.Error != nil {
					t.Fatalf("error querying products: %v", tx.Error)
				}

				comparePaginations(t, test.cursorRequest, test.wantCursor)
			}
		})
	}
}

func TestWithPreloadAndWhere(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		toMigrate     []*TestProduct
		pageRequest   *pagepagination.Pagination
		wantPage      *wantPagePagination
		cursorRequest *cursorpagination.Pagination
		wantCursor    *wantCursorPagination
	}{
		"UnPaged one item, not filtered": {
			toMigrate: []*TestProduct{
				{Code: "1", Price: TestPrice{Amount: 1, Currency: "EUR"}},
				{Code: "2", Price: TestPrice{Amount: 2, Currency: "EUR"}},
				{Code: "3", Price: TestPrice{Amount: 3, Currency: "EUR"}},
				{Code: "4", Price: TestPrice{Amount: 4, Currency: "EUR"}},
				{Code: "5", Price: TestPrice{Amount: 5, Currency: "EUR"}},
			},
			pageRequest: pagepagination.UnPaged(),
			wantPage: &wantPagePagination{
				page:             0,
				size:             0,
				totalElements:    4,
				totalElementsSet: true,
			},
			cursorRequest: cursorpagination.UnPaged(),
			wantCursor: &wantCursorPagination{
				size:             0,
				cursors:          nil,
				totalElements:    4,
				totalElementsSet: true,
			},
		},
		"Paged 1/2 items": {
			toMigrate: []*TestProduct{
				{Code: "1", Price: TestPrice{Amount: 1, Currency: "EUR"}},
				{Code: "2", Price: TestPrice{Amount: 2, Currency: "EUR"}},
				{Code: "3", Price: TestPrice{Amount: 3, Currency: "EUR"}},
				{Code: "4", Price: TestPrice{Amount: 4, Currency: "EUR"}},
				{Code: "5", Price: TestPrice{Amount: 5, Currency: "EUR"}},
			},
			pageRequest: pagepagination.Must(0, 2),
			wantPage: &wantPagePagination{
				page:             0,
				size:             2,
				totalElements:    4,
				totalElementsSet: true,
			},
			cursorRequest: cursorpagination.Must(2, cursorpagination.Asc("id", nil)),
			wantCursor: &wantCursorPagination{
				size:             2,
				cursors:          []cursorpagination.Cursor{cursorpagination.Asc("id", nil)},
				totalElements:    4,
				totalElementsSet: true,
			},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			db := setupDB(t)

			txCreate := db.CreateInBatches(&test.toMigrate, len(test.toMigrate))
			if txCreate.Error != nil {
				t.Fatal(txCreate.Error)
			}

			{
				tx := db.Clauses(test.pageRequest).Preload("Price").Where("code > 1").Find(&[]*TestProduct{})
				if tx.Error != nil {
					t.Fatal(tx.Error)
				}

				comparePaginations(t, test.pageRequest, test.wantPage)
			}
			{
				tx := db.Clauses(test.cursorRequest).Preload("Price").Where("code > 1").Find(&[]*TestProduct{})
				if tx.Error != nil {
					t.Fatal(tx.Error)
				}

				comparePaginations(t, test.cursorRequest, test.wantCursor)
			}
		})
	}
}

func TestWithJoins(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		toMigrate     []*TestProduct
		pageRequest   *pagepagination.Pagination
		wantPage      *wantPagePagination
		cursorRequest *cursorpagination.Pagination
		wantCursor    *wantCursorPagination
	}{
		"UnPaged one item, not filtered": {
			toMigrate: []*TestProduct{
				{Code: "1", Price: TestPrice{Amount: 1, Currency: "EUR"}},
			},
			pageRequest: pagepagination.UnPaged(),
			wantPage: &wantPagePagination{
				page:             0,
				size:             0,
				totalElements:    1,
				totalElementsSet: true,
			},
			cursorRequest: cursorpagination.UnPaged(),
			wantCursor: &wantCursorPagination{
				size:             0,
				cursors:          nil,
				totalElements:    1,
				totalElementsSet: true,
			},
		},
		"Paged 1/2 items": {
			toMigrate: []*TestProduct{
				{Code: "1", Price: TestPrice{Amount: 1, Currency: "EUR"}},
				{Code: "2", Price: TestPrice{Amount: 2, Currency: "EUR"}},
			},
			pageRequest: pagepagination.Must(0, 1),
			wantPage: &wantPagePagination{
				page:             0,
				size:             1,
				totalElements:    2,
				totalElementsSet: true,
			},
			cursorRequest: cursorpagination.Must(1, cursorpagination.Asc("test_products.id", nil)),
			wantCursor: &wantCursorPagination{
				size:             1,
				cursors:          []cursorpagination.Cursor{cursorpagination.Asc("test_products.id", nil)},
				totalElements:    2,
				totalElementsSet: true,
			},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			db := setupDB(t)

			txCreate := db.CreateInBatches(&test.toMigrate, len(test.toMigrate))
			if txCreate.Error != nil {
				t.Fatal(txCreate.Error)
			}

			{
				tx := db.Clauses(test.pageRequest).Joins("Price").Find(&[]*TestProduct{})
				if tx.Error != nil {
					t.Fatal(tx.Error)
				}

				comparePaginations(t, test.pageRequest, test.wantPage)
			}
			{
				tx := db.Clauses(test.cursorRequest).Joins("Price").Find(&[]*TestProduct{})
				if tx.Error != nil {
					t.Fatal(tx.Error)
				}

				comparePaginations(t, test.cursorRequest, test.wantCursor)
			}
		})
	}
}

func TestWithJoinsWhereClause(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		toMigrate     []*TestProduct
		where         any
		pageRequest   *pagepagination.Pagination
		wantPage      *wantPagePagination
		cursorRequest *cursorpagination.Pagination
		wantCursor    *wantCursorPagination
	}{
		"UnPaged one item, not filtered": {
			toMigrate: []*TestProduct{
				{Code: "1", Price: TestPrice{Amount: 1, Currency: "EUR"}},
			},
			where:       "1=1",
			pageRequest: pagepagination.UnPaged(),
			wantPage: &wantPagePagination{
				page:             0,
				size:             0,
				totalElements:    1,
				totalElementsSet: true,
			},
			cursorRequest: cursorpagination.UnPaged(),
			wantCursor: &wantCursorPagination{
				size:             0,
				cursors:          nil,
				totalElements:    1,
				totalElementsSet: true,
			},
		},
		"Paged 1/2 items": {
			toMigrate: []*TestProduct{
				{Code: "1", Price: TestPrice{Amount: 1, Currency: "EUR"}},
				{Code: "2", Price: TestPrice{Amount: 2, Currency: "EUR"}},
			},
			where:       "Price.amount > 1",
			pageRequest: pagepagination.Must(0, 1),
			wantPage: &wantPagePagination{
				page:             0,
				size:             1,
				totalElements:    1,
				totalElementsSet: true,
			},
			cursorRequest: cursorpagination.Must(1, cursorpagination.Asc("test_products.id", nil)),
			wantCursor: &wantCursorPagination{
				size:             1,
				cursors:          []cursorpagination.Cursor{cursorpagination.Asc("test_products.id", nil)},
				totalElements:    1,
				totalElementsSet: true,
			},
		},
		"Paged 2/2 items": {
			toMigrate: []*TestProduct{
				{Code: "1", Price: TestPrice{Amount: 1, Currency: "EUR"}},
				{Code: "2", Price: TestPrice{Amount: 2, Currency: "EUR"}},
				{Code: "3", Price: TestPrice{Amount: 3, Currency: "EUR"}},
				{Code: "4", Price: TestPrice{Amount: 4, Currency: "EUR"}},
			},
			pageRequest: pagepagination.Must(0, 2),
			where:       "Price.amount >= 2",
			wantPage: &wantPagePagination{
				page:             0,
				size:             2,
				totalElements:    3,
				totalElementsSet: true,
			},
			cursorRequest: cursorpagination.Must(2, cursorpagination.Asc("test_products.id", nil)),
			wantCursor: &wantCursorPagination{
				size:             2,
				cursors:          []cursorpagination.Cursor{cursorpagination.Asc("test_products.id", nil)},
				totalElements:    3,
				totalElementsSet: true,
			},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			db := setupDB(t)

			txCreate := db.CreateInBatches(&test.toMigrate, len(test.toMigrate))
			if txCreate.Error != nil {
				t.Fatal(txCreate.Error)
			}

			var products []*TestProduct

			{
				tx := db.Clauses(test.pageRequest).Joins("Price").Where(test.where).Find(&products)
				if tx.Error != nil {
					t.Fatal(tx.Error)
				}

				comparePaginations(t, test.pageRequest, test.wantPage)
			}
			{
				tx := db.Clauses(test.cursorRequest).Joins("Price").Where(test.where).Find(&products)
				if tx.Error != nil {
					t.Fatal(tx.Error)
				}

				comparePaginations(t, test.cursorRequest, test.wantCursor)
			}
		})
	}
}

func TestTable(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		toMigrate     []*TestStruct
		pageRequest   *pagepagination.Pagination
		wantPage      *wantPagePagination
		cursorRequest *cursorpagination.Pagination
		wantCursor    *wantCursorPagination
	}{
		"UnPaged one item": {
			toMigrate: []*TestStruct{
				{Code: "1"},
			},
			pageRequest: pagepagination.UnPaged(),
			wantPage: &wantPagePagination{
				page:             0,
				size:             0,
				totalElements:    1,
				totalElementsSet: true,
			},
			cursorRequest: cursorpagination.UnPaged(),
			wantCursor: &wantCursorPagination{
				size:             0,
				cursors:          nil,
				totalElements:    1,
				totalElementsSet: true,
			},
		},
		"UnPaged several items": {
			toMigrate: []*TestStruct{
				{Code: "1", Price: 1}, {Code: "2", Price: 2},
			},
			pageRequest: pagepagination.UnPaged(),
			wantPage: &wantPagePagination{
				page:             0,
				size:             0,
				totalElements:    2,
				totalElementsSet: true,
			},
			cursorRequest: cursorpagination.UnPaged(),
			wantCursor: &wantCursorPagination{
				size:             0,
				cursors:          nil,
				totalElements:    2,
				totalElementsSet: true,
			},
		},
		"Paged 1/2 items": {
			toMigrate: []*TestStruct{
				{Code: "1", Price: 1}, {Code: "2", Price: 2},
			},
			pageRequest: pagepagination.Must(1, 1),
			wantPage: &wantPagePagination{
				page:             1,
				size:             1,
				totalElements:    2,
				totalElementsSet: true,
			},
			cursorRequest: cursorpagination.Must(1, cursorpagination.Asc("id", nil)),
			wantCursor: &wantCursorPagination{
				size:             1,
				cursors:          []cursorpagination.Cursor{cursorpagination.Asc("id", nil)},
				totalElements:    2,
				totalElementsSet: true,
			},
		},
		"Paged 0/2 items, size 2": {
			toMigrate: []*TestStruct{
				{Code: "1", Price: 1}, {Code: "2", Price: 2},
			},
			pageRequest: pagepagination.Must(0, 2),
			wantPage: &wantPagePagination{
				page:             0,
				size:             2,
				totalElements:    2,
				totalElementsSet: true,
			},
			cursorRequest: cursorpagination.Must(2, cursorpagination.Asc("id", nil)),
			wantCursor: &wantCursorPagination{
				size:             2,
				cursors:          []cursorpagination.Cursor{cursorpagination.Asc("id", nil)},
				totalElements:    2,
				totalElementsSet: true,
			},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			db := setupDB(t)

			txCreate := db.CreateInBatches(&test.toMigrate, len(test.toMigrate))
			if txCreate.Error != nil {
				t.Fatal(txCreate.Error)
			}

			{
				tx := db.Clauses(test.pageRequest).Table("test_structs").Find(&map[string]any{})
				if tx.Error != nil {
					t.Fatal(tx.Error)
				}

				comparePaginations(t, test.pageRequest, test.wantPage)
			}
			{
				tx := db.Clauses(test.cursorRequest).Table("test_structs").Find(&map[string]any{})
				if tx.Error != nil {
					t.Fatal(tx.Error)
				}

				comparePaginations(t, test.cursorRequest, test.wantCursor)
			}
		})
	}
}

func TestTableWithWhere(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		toMigrate     []*TestStruct
		where         string
		pageRequest   *pagepagination.Pagination
		wantPage      *wantPagePagination
		cursorRequest *cursorpagination.Pagination
		wantCursor    *wantCursorPagination
	}{
		"UnPaged one item, not filtered": {
			toMigrate: []*TestStruct{
				{Code: "1", Price: 1},
			},
			where:       "price < 100",
			pageRequest: pagepagination.UnPaged(),
			wantPage: &wantPagePagination{
				page:             0,
				size:             0,
				totalElements:    1,
				totalElementsSet: true,
			},
			cursorRequest: cursorpagination.UnPaged(),
			wantCursor: &wantCursorPagination{
				size:             0,
				cursors:          nil,
				totalElements:    1,
				totalElementsSet: true,
			},
		},
		"UnPaged one item, filtered out": {
			toMigrate: []*TestStruct{
				{Code: "1", Price: 1},
			},
			where:       "price > 100",
			pageRequest: pagepagination.UnPaged(),
			wantPage: &wantPagePagination{
				page:             0,
				size:             0,
				totalElements:    0,
				totalElementsSet: true,
			},
			cursorRequest: cursorpagination.UnPaged(),
			wantCursor: &wantCursorPagination{
				size:             0,
				cursors:          nil,
				totalElements:    0,
				totalElementsSet: true,
			},
		},
		"UnPaged two items, one filtered out": {
			toMigrate: []*TestStruct{
				{Code: "1", Price: 1}, {Code: "100", Price: 100},
			},
			where:       "price > 50",
			pageRequest: pagepagination.UnPaged(),
			wantPage: &wantPagePagination{
				page:             0,
				size:             0,
				totalElements:    1,
				totalElementsSet: true,
			},
			cursorRequest: cursorpagination.UnPaged(),
			wantCursor: &wantCursorPagination{
				size:             0,
				cursors:          nil,
				totalElements:    1,
				totalElementsSet: true,
			},
		},
		"Paged four items, two filtered out": {
			toMigrate: []*TestStruct{
				{Code: "1", Price: 1},
				{Code: "2", Price: 2},
				{Code: "3", Price: 100},
				{Code: "4", Price: 200},
			},
			where:       "price > 50",
			pageRequest: pagepagination.Must(0, 1),
			wantPage: &wantPagePagination{
				page:             0,
				size:             1,
				totalElements:    2,
				totalElementsSet: true,
			},
			cursorRequest: cursorpagination.Must(1, cursorpagination.Asc("id", nil)),
			wantCursor: &wantCursorPagination{
				size:             1,
				cursors:          []cursorpagination.Cursor{cursorpagination.Asc("id", nil)},
				totalElements:    2,
				totalElementsSet: true,
			},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			db := setupDB(t)

			txCreate := db.CreateInBatches(&test.toMigrate, len(test.toMigrate))
			if txCreate.Error != nil {
				t.Fatal(txCreate.Error)
			}

			{
				tx := db.Clauses(test.pageRequest).Where(test.where).Table("test_structs").Find(&map[string]any{})
				if tx.Error != nil {
					t.Fatal(tx.Error)
				}

				comparePaginations(t, test.pageRequest, test.wantPage)
			}
			{
				tx := db.Clauses(test.cursorRequest).Where(test.where).Table("test_structs").Find(&map[string]any{})
				if tx.Error != nil {
					t.Fatal(tx.Error)
				}

				comparePaginations(t, test.cursorRequest, test.wantCursor)
			}
		})
	}
}

func TestDistinct(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		toMigrate     []*TestStruct
		pageRequest   *pagepagination.Pagination
		wantPage      *wantPagePagination
		cursorRequest *cursorpagination.Pagination
		wantCursor    *wantCursorPagination
	}{
		"UnPaged two items, same price": {
			toMigrate: []*TestStruct{
				{Code: "1", Price: 1},
				{Code: "2", Price: 1},
			},
			pageRequest: pagepagination.UnPaged(),
			wantPage: &wantPagePagination{
				page:             0,
				size:             0,
				totalElements:    1,
				totalElementsSet: true,
			},
			cursorRequest: cursorpagination.UnPaged(),
			wantCursor: &wantCursorPagination{
				size:             0,
				cursors:          nil,
				totalElements:    1,
				totalElementsSet: true,
			},
		},
		"UnPaged four items, two different prices": {
			toMigrate: []*TestStruct{
				{Code: "1", Price: 1},
				{Code: "2", Price: 2},
				{Code: "3", Price: 1},
				{Code: "4", Price: 2},
			},
			pageRequest: pagepagination.UnPaged(),
			wantPage: &wantPagePagination{
				page:             0,
				size:             0,
				totalElements:    2,
				totalElementsSet: true,
			},
			cursorRequest: cursorpagination.UnPaged(),
			wantCursor: &wantCursorPagination{
				size:             0,
				cursors:          nil,
				totalElements:    2,
				totalElementsSet: true,
			},
		},
		"UnPaged four items, four different prices": {
			toMigrate: []*TestStruct{
				{Code: "1", Price: 1},
				{Code: "2", Price: 2},
				{Code: "3", Price: 3},
				{Code: "4", Price: 4},
			},
			pageRequest: pagepagination.UnPaged(),
			wantPage: &wantPagePagination{
				page:             0,
				size:             0,
				totalElements:    4,
				totalElementsSet: true,
			},
			cursorRequest: cursorpagination.UnPaged(),
			wantCursor: &wantCursorPagination{
				size:             0,
				cursors:          nil,
				totalElements:    4,
				totalElementsSet: true,
			},
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			db := setupDB(t)

			txCreate := db.CreateInBatches(&test.toMigrate, len(test.toMigrate))
			if txCreate.Error != nil {
				t.Fatal(txCreate.Error)
			}

			{
				tx := db.Clauses(test.pageRequest).Distinct("price").Model(&TestStruct{}).Find(&map[string]any{})
				if tx.Error != nil {
					t.Fatal(tx.Error)
				}

				comparePaginations(t, test.pageRequest, test.wantPage)
			}
			{
				tx := db.Clauses(test.cursorRequest).Distinct("price").Model(&TestStruct{}).Find(&map[string]any{})
				if tx.Error != nil {
					t.Fatal(tx.Error)
				}

				comparePaginations(t, test.cursorRequest, test.wantCursor)
			}
		})
	}
}

func TestPaGorminatorNil(t *testing.T) {
	t.Parallel()

	db := setupDB(t)

	var products []*TestStruct
	db.Clauses(nil).Find(&products)
}

func TestContextCancelledAfterPagorminator(t *testing.T) {
	t.Parallel()

	toMigrate := []*TestStruct{
		{Code: "1", Price: 1},
		{Code: "2", Price: 2},
	}
	pageRequest := pagepagination.UnPaged()
	want := &wantPagePagination{
		page:             0,
		size:             0,
		totalElements:    2,
		totalElementsSet: true,
	}

	db := setupDB(t).Debug()

	err := db.CreateInBatches(&toMigrate, len(toMigrate)).Error
	if err != nil {
		t.Fatal(err)
	}

	var products []*TestStruct

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// cancel after pagorminator:count has run
	errRegisteringCallback := db.Callback().Query().After("pagorminator:count").Register("cancel:ctx", func(_ *gorm.DB) {
		cancel()
	})
	if errRegisteringCallback != nil {
		t.Fatalf("can't register callback: %v", errRegisteringCallback)
	}

	errFindingProducts := db.WithContext(ctx).Clauses(pageRequest).Find(&products).Error
	if !errors.Is(errFindingProducts, context.Canceled) {
		t.Fatalf("expecting context cancelled: %v", errFindingProducts)
	}

	comparePaginations(t, pageRequest, want)
}

func TestCursorPaginationSingleColumn(t *testing.T) {
	t.Parallel()

	db := setupDB(t)
	toMigrate := []*TestStruct{
		{Code: "A", Price: 2},
		{Code: "B", Price: 1},
		{Code: "C", Price: 3},
	}

	if txCreate := db.CreateInBatches(&toMigrate, len(toMigrate)); txCreate.Error != nil {
		t.Fatal(txCreate.Error)
	}

	pageRequest := cursorpagination.Must(2, cursorpagination.Desc("price", 2))

	var products []*TestStruct
	if tx := db.Clauses(pageRequest).Find(&products); tx.Error != nil {
		t.Fatal(tx.Error)
	}

	if len(products) != 1 || products[0].Price != 1 {
		t.Errorf("unexpected result: %+v", products)
	}

	wantPage := &wantCursorPagination{
		size: 2,
		cursors: []cursorpagination.Cursor{
			cursorpagination.Desc("price", 2),
		},
		totalElements:    3,
		totalElementsSet: true,
	}
	comparePaginations(t, pageRequest, wantPage)
}

func TestCursorPaginationMultiColumnSort(t *testing.T) {
	t.Parallel()

	db := setupDB(t)
	toMigrate := []*TestStruct{
		{Code: "A", Price: 1},
		{Code: "A", Price: 3},
		{Code: "A", Price: 2},
		{Code: "B", Price: 3},
	}

	if txCreate := db.CreateInBatches(&toMigrate, len(toMigrate)); txCreate.Error != nil {
		t.Fatal(txCreate.Error)
	}

	pageRequest := cursorpagination.Must(3, cursorpagination.Asc("code", "A"), cursorpagination.Desc("price", 2))

	var products []*TestStruct
	if tx := db.Clauses(pageRequest).Find(&products); tx.Error != nil {
		t.Fatal(tx.Error)
	}

	expected := []struct {
		code  string
		price uint
	}{
		{code: "A", price: 1},
		{code: "B", price: 3},
	}
	assertStructs(t, expected, products)

	wantPage := &wantCursorPagination{
		size: 3,
		cursors: []cursorpagination.Cursor{
			cursorpagination.Asc("code", "A"),
			cursorpagination.Desc("price", 2),
		},
		totalElements:    4,
		totalElementsSet: true,
	}
	comparePaginations(t, pageRequest, wantPage)
}

func TestCursorPaginationUnPaged(t *testing.T) {
	t.Parallel()

	db := setupDB(t)
	toMigrate := []*TestStruct{
		{Code: "A", Price: 1},
		{Code: "B", Price: 2},
		{Code: "C", Price: 3},
	}

	if txCreate := db.CreateInBatches(&toMigrate, len(toMigrate)); txCreate.Error != nil {
		t.Fatal(txCreate.Error)
	}

	pageRequest := cursorpagination.Must(0, cursorpagination.Asc("id", nil))

	var products []*TestStruct
	if tx := db.Clauses(pageRequest).Find(&products); tx.Error != nil {
		t.Fatal(tx.Error)
	}

	if len(products) != 3 {
		t.Errorf("unexpected result size: %d", len(products))
	}

	wantPage := &wantCursorPagination{
		size: 0,
		cursors: []cursorpagination.Cursor{
			cursorpagination.Asc("id", nil),
		},
		totalElements:    3,
		totalElementsSet: true,
	}
	comparePaginations(t, pageRequest, wantPage)
}

func TestCursorPaginationFirstPageWithoutWhere(t *testing.T) {
	t.Parallel()

	db := setupDB(t)
	toMigrate := []*TestStruct{
		{Code: "A", Price: 1},
		{Code: "B", Price: 3},
		{Code: "C", Price: 2},
	}

	if txCreate := db.CreateInBatches(&toMigrate, len(toMigrate)); txCreate.Error != nil {
		t.Fatal(txCreate.Error)
	}

	pageRequest := cursorpagination.Must(2, cursorpagination.Desc("price", nil))

	var products []*TestStruct
	if tx := db.Clauses(pageRequest).Find(&products); tx.Error != nil {
		t.Fatal(tx.Error)
	}

	if len(products) != 2 || products[0].Price != 3 || products[1].Price != 2 {
		t.Errorf("unexpected result: %+v", products)
	}

	wantPage := &wantCursorPagination{
		size: 2,
		cursors: []cursorpagination.Cursor{
			cursorpagination.Desc("price", nil),
		},
		totalElements:    3,
		totalElementsSet: true,
	}
	comparePaginations(t, pageRequest, wantPage)
}

func TestCursorPaginationTotalElementsIgnoreCursorWhere(t *testing.T) {
	t.Parallel()

	db := setupDB(t)
	toMigrate := []*TestStruct{
		{Model: gorm.Model{ID: 1}, Code: "A", Price: 1},
		{Model: gorm.Model{ID: 2}, Code: "B", Price: 2},
		{Model: gorm.Model{ID: 3}, Code: "C", Price: 100},
		{Model: gorm.Model{ID: 4}, Code: "D", Price: 200},
	}

	if txCreate := db.CreateInBatches(&toMigrate, len(toMigrate)); txCreate.Error != nil {
		t.Fatal(txCreate.Error)
	}

	pageRequest := cursorpagination.Must(1, cursorpagination.Asc("id", 3))

	var products []*TestStruct
	if tx := db.Clauses(pageRequest).Where("price > 50").Find(&products); tx.Error != nil {
		t.Fatal(tx.Error)
	}

	if len(products) != 1 || products[0].Code != "D" {
		t.Errorf("unexpected result: %+v", products)
	}

	wantPage := &wantCursorPagination{
		size: 1,
		cursors: []cursorpagination.Cursor{
			cursorpagination.Asc("id", 3),
		},
		totalElements:    2,
		totalElementsSet: true,
	}
	comparePaginations(t, pageRequest, wantPage)
}

func TestPaginationQuotesColumnNames(t *testing.T) {
	t.Parallel()

	db := setupDB(t).Session(&gorm.Session{DryRun: true})
	columnName := "code DESC, id"

	var quotedColumn strings.Builder
	db.QuoteTo(&quotedColumn, columnName)

	cursorRequest := cursorpagination.Must(1, cursorpagination.Asc(columnName, "value"))

	cursorTx := db.Clauses(cursorRequest).Find(&[]*TestStruct{})
	if cursorTx.Error != nil {
		t.Fatalf("failed to build cursor query: %v", cursorTx.Error)
	}

	cursorSQL := cursorTx.Statement.SQL.String()
	if !strings.Contains(cursorSQL, quotedColumn.String()+" > ?") ||
		!strings.Contains(cursorSQL, "ORDER BY "+quotedColumn.String()) {
		t.Fatalf("column name was not quoted as a single identifier: %q", cursorSQL)
	}

	pageRequest := pagepagination.Must(0, 1, pageshared.Asc(columnName))

	pageTx := db.Clauses(pageRequest).Find(&[]*TestStruct{})
	if pageTx.Error != nil {
		t.Fatalf("failed to build offset query: %v", pageTx.Error)
	}

	pageSQL := pageTx.Statement.SQL.String()
	if !strings.Contains(pageSQL, "ORDER BY "+quotedColumn.String()) {
		t.Fatalf("sort column name was not quoted as a single identifier: %q", pageSQL)
	}
}

func TestRemoveExpressionCursorDirect(t *testing.T) {
	t.Parallel()

	cursor := clauseExpressionCursor(t)

	filtered, result := removeExpression(cursor)
	if !result.removed || result.keep || filtered != nil {
		t.Fatalf("removeExpression() = (%v, %+v), want (nil, {removed:true keep:false})", filtered, result)
	}
}

func TestRemoveExpressionCursorPointer(t *testing.T) {
	t.Parallel()

	cursor := clauseExpressionCursor(t)
	cursorPointer := &cursor

	filtered, result := removeExpression(cursorPointer)
	if !result.removed || result.keep || filtered != nil {
		t.Fatalf("removeExpression() = (%v, %+v), want (nil, {removed:true keep:false})", filtered, result)
	}
}

func TestRemoveExpressionNested(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		expression    clause.Expression
		wantRemoved   bool
		wantExprCount int
	}{
		"and mixed": {
			expression: clause.AndConditions{Exprs: []clause.Expression{
				clause.Eq{Column: "code", Value: "A"},
				clauseExpressionCursor(t),
			}},
			wantRemoved:   true,
			wantExprCount: 1,
		},
		"or mixed": {
			expression: clause.OrConditions{Exprs: []clause.Expression{
				clause.Gt{Column: "id", Value: 1},
				clauseExpressionCursor(t),
			}},
			wantRemoved:   true,
			wantExprCount: 1,
		},
		"not mixed": {
			expression: clause.NotConditions{Exprs: []clause.Expression{
				clause.Eq{Column: "code", Value: "A"},
				clauseExpressionCursor(t),
			}},
			wantRemoved:   true,
			wantExprCount: 1,
		},
		"and cursor only": {
			expression: clause.AndConditions{Exprs: []clause.Expression{
				clauseExpressionCursor(t),
			}},
			wantRemoved:   true,
			wantExprCount: 0,
		},
		"nested cursor": {
			expression: clause.AndConditions{Exprs: []clause.Expression{
				clause.OrConditions{Exprs: []clause.Expression{
					clause.Eq{Column: "code", Value: "A"},
					clauseExpressionCursor(t),
				}},
			}},
			wantRemoved:   true,
			wantExprCount: 1,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			filtered, result := removeExpression(test.expression)
			if result.removed != test.wantRemoved {
				t.Fatalf("removed = %v, want %v", result.removed, test.wantRemoved)
			}

			if test.wantExprCount == 0 {
				if result.keep || filtered != nil {
					t.Fatalf("filtered = (%v, %+v), want (nil, keep:false)", filtered, result)
				}

				return
			}

			if !result.keep {
				t.Fatalf("keep = false, want true")
			}

			switch expression := filtered.(type) {
			case clause.AndConditions:
				if len(expression.Exprs) != test.wantExprCount {
					t.Fatalf("expression count = %d, want %d", len(expression.Exprs), test.wantExprCount)
				}
			case clause.OrConditions:
				if len(expression.Exprs) != test.wantExprCount {
					t.Fatalf("expression count = %d, want %d", len(expression.Exprs), test.wantExprCount)
				}
			case clause.NotConditions:
				if len(expression.Exprs) != test.wantExprCount {
					t.Fatalf("expression count = %d, want %d", len(expression.Exprs), test.wantExprCount)
				}
			}
		})
	}
}

func TestRemoveCursorWhereExprNoExpressions(t *testing.T) {
	t.Parallel()

	filtered, removed := removeCursorWhereExpr([]clause.Expression{
		clauseExpressionCursor(t),
	})
	if removed != true {
		t.Fatalf("removed = false, want true")
	}

	if len(filtered) != 0 {
		t.Fatalf("filtered expression count = %d, want 0", len(filtered))
	}
}

func TestRemoveCursorWhereClauseFromCountSQL(t *testing.T) {
	t.Parallel()

	db := setupDB(t).Session(&gorm.Session{DryRun: true})
	cursorRequest := cursorpagination.Must(1, cursorpagination.Asc("id", 1))

	tx := db.Model(&TestStruct{}).Clauses(cursorRequest).Where("code = ?", "A")
	if tx.Error != nil {
		t.Fatalf("failed to build cursor query: %v", tx.Error)
	}

	PaGorminator{}.removeCursorWhereClause(tx)
	delete(tx.Statement.Clauses, "LIMIT")
	delete(tx.Statement.Clauses, "OFFSET")

	var count int64

	tx = tx.Count(&count)

	sql := tx.Statement.SQL.String()
	if strings.Contains(sql, "`id`") {
		t.Fatalf("count SQL still contains cursor condition: %q", sql)
	}

	if !strings.Contains(sql, "code = ?") {
		t.Fatalf("count SQL removed non-cursor condition: %q", sql)
	}
}

func FuzzRemoveCursorWhereExpr(f *testing.F) {
	f.Add(uint8(0), uint8(0), false, false)
	f.Add(uint8(1), uint8(1), true, true)
	f.Add(uint8(3), uint8(2), true, false)

	f.Fuzz(func(t *testing.T, depth, kind uint8, cursorAtLeaf, usePointer bool) {
		depth %= 5
		expression := fuzzWhereExpression(depth, kind, cursorAtLeaf, usePointer)

		filtered, removed := removeCursorWhereExpr([]clause.Expression{expression})

		if removed != containsCursorWhereExpression(expression) {
			t.Fatalf("removed = %v, want %v", removed, containsCursorWhereExpression(expression))
		}

		if containsCursorWhereExpression(filtered) {
			t.Fatalf("filtered expressions still contain cursor wrapper: %#v", filtered)
		}
	})
}

func fuzzWhereExpression(
	depth uint8,
	kind uint8,
	cursorAtLeaf bool,
	usePointer bool,
) clause.Expression {
	if depth == 0 {
		if cursorAtLeaf {
			cursor := internal.NewCursorWhereExpression(clause.Eq{
				Column: "fuzz_id",
				Value:  1,
			})
			if usePointer {
				return &cursor
			}

			return cursor
		}

		return clause.Eq{Column: "fuzz_code", Value: "A"}
	}

	left := fuzzWhereExpression(depth-1, kind, cursorAtLeaf, usePointer)
	right := fuzzWhereExpression(depth-1, kind+1, !cursorAtLeaf, usePointer)

	switch kind % 3 {
	case 0:
		return clause.AndConditions{Exprs: []clause.Expression{left, right}}
	case 1:
		return clause.OrConditions{Exprs: []clause.Expression{left, right}}
	default:
		return clause.NotConditions{Exprs: []clause.Expression{left, right}}
	}
}

func containsCursorWhereExpression(expressions any) bool {
	switch expression := expressions.(type) {
	case nil:
		return false
	case internal.CursorWhereExpression:
		return true
	case *internal.CursorWhereExpression:
		return true
	case []clause.Expression:
		for _, item := range expression {
			if containsCursorWhereExpression(item) {
				return true
			}
		}
	case clause.AndConditions:
		return containsCursorWhereExpression(expression.Exprs)
	case clause.OrConditions:
		return containsCursorWhereExpression(expression.Exprs)
	case clause.NotConditions:
		return containsCursorWhereExpression(expression.Exprs)
	}

	return false
}

func clauseExpressionCursor(t *testing.T) internal.CursorWhereExpression {
	t.Helper()

	return internal.NewCursorWhereExpression(clause.Gt{
		Column: "id",
		Value:  1,
	})
}

func setupDB(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())), &gorm.Config{})
	if err != nil {
		t.Fatal("failed to connect database")
	}

	// Migrate the schema
	err = db.AutoMigrate(&TestStruct{}, &TestProduct{}, &TestPrice{})
	if err != nil {
		t.Fatal(err)
	}

	err = db.Use(PaGorminator{Debug: true})
	if err != nil {
		t.Fatal(err)
	}

	return db
}

func toExpectedPagination(got Pagination) any {
	if got == nil {
		return nil
	}

	totalElements, totalElementsSet := got.TotalElements()

	switch actual := got.(type) {
	case *pagepagination.Pagination:
		return &wantPagePagination{
			page:             actual.Page(),
			size:             actual.Size(),
			sort:             actual.Sort(),
			totalElements:    totalElements,
			totalElementsSet: totalElementsSet,
		}
	case *cursorpagination.Pagination:
		return &wantCursorPagination{
			size:             actual.Size(),
			cursors:          actual.Cursors(),
			totalElements:    totalElements,
			totalElementsSet: totalElementsSet,
		}
	default:
		return nil
	}
}

func assertStructs(t *testing.T, expected []struct {
	code  string
	price uint
}, products []*TestStruct,
) {
	t.Helper()

	if len(products) != len(expected) {
		t.Errorf("unexpected result size: got %d, want %d", len(products), len(expected))
	}

	for i := range expected {
		if products[i].Code != expected[i].code || products[i].Price != expected[i].price {
			t.Errorf(
				"unexpected result at %d: got (%s,%d), want (%s,%d)",
				i,
				products[i].Code,
				products[i].Price,
				expected[i].code,
				expected[i].price,
			)
		}
	}
}

type (
	TestStruct struct {
		gorm.Model

		Code  string
		Price uint
	}

	TestProduct struct {
		gorm.Model

		Code  string
		Price TestPrice
	}

	TestPrice struct {
		gorm.Model

		Amount        uint
		Currency      string
		TestProductID uint
	}

	wantPagePagination struct {
		page             int
		size             int
		sort             []pageshared.Order
		totalElements    int64
		totalElementsSet bool
	}

	wantCursorPagination struct {
		size             int
		cursors          []cursorpagination.Cursor
		totalElements    int64
		totalElementsSet bool
	}
)

func compareTestStructs(t *testing.T, got, want []*TestStruct) {
	t.Helper()

	if diff := cmp.Diff(
		want,
		got,
		cmpopts.IgnoreFields(TestStruct{}, "Model"),
	); diff != "" {
		t.Errorf("diff (-want +got):\n%s", diff)
	}
}

func comparePaginations(t *testing.T, got Pagination, want any) {
	t.Helper()

	switch actual := got.(type) {
	case *pagepagination.Pagination:
		if diff := cmp.Diff(
			want,
			toExpectedPagination(actual),
			cmp.AllowUnexported(wantPagePagination{}),
		); diff != "" {
			t.Errorf("diff (-want +got):\n%s", diff)
		}
	case *cursorpagination.Pagination:
		if diff := cmp.Diff(
			want,
			toExpectedPagination(actual),
			cmp.AllowUnexported(wantCursorPagination{}, cursorpagination.Cursor{}),
			cmpopts.EquateEmpty(),
		); diff != "" {
			t.Errorf("diff (-want +got):\n%s", diff)
		}
	}
}
