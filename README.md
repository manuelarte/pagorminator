# 📃 PaGorminator

[![CI](https://github.com/manuelarte/pagorminator/actions/workflows/ci.yml/badge.svg)](https://github.com/manuelarte/pagorminator/actions/workflows/ci.yml)
![coverage](https://raw.githubusercontent.com/manuelarte/pagorminator/badges/.badges/main/coverage.svg)
[![Go Reference](https://pkg.go.dev/badge/github.com/manuelarte/pagorminator.svg)](https://pkg.go.dev/github.com/manuelarte/pagorminator)
[![OpenSSF Best Practices](https://www.bestpractices.dev/projects/10813/badge)](https://www.bestpractices.dev/projects/10813)
![version](https://img.shields.io/github/v/release/manuelarte/pagorminator)

Gorm plugin to add **Pagination** to your select queries

<img src="pagorminator_logo.png" alt="logo" width="256" height="256"/>

## ⬇️ How to install it

```bash
go get -u -v github.com/manuelarte/pagorminator
```

## 🚀 Features

### Page Pagination

#### Page Pagination Basic Usage

```go
db, err := gorm.Open(sqlite.Open("file:mem?mode=memory&cache=shared"), &gorm.Config{})
if err != nil {
    panic("failed to connect database")
}
// Initialize GORM with PaGorminator plugin
db.Use(pagorminator.PaGorminator{})

// Create a page request (page 0, size 10)
pageRequest, err := pagepagination.New(0, 10)
if err != nil {
    // Handle error
}

// Apply pagination to your query
var products []*Product
if err := db.Clauses(pageRequest).Find(&products).Error; err != nil {
    // Handle error
}

// Access pagination information
if totalElements, set := pageRequest.TotalElements(); set {
    fmt.Printf("Total elements: %d\n", totalElements)
}
fmt.Printf("Total pages: %d\n", pageRequest.TotalPages())
```

#### Page Pagination Parameters

The pagination needs the following data:

+ `page`: page number, e.g. `0` (zero-based indexing)
+ `size`: page size, e.g. `10`
+ `sort`: to apply sorting, e.g. `id desc`

**The plugin will automatically calculate the total number of elements**.
Use `TotalElements()` to get the total and whether it has been set, and `TotalPages()` to get the page count.
The pagination starts at index `0`, e.g., if the total pages is `6`, then the pagination index goes from `0` to `5`.

#### Sorting

You can add sorting to your pagination request:

```go
// Single sort criterion
pageRequest, err := pagepagination.New(0, 10, pageshared.Desc("id"))

// Multiple sort criteria
pageRequest, err = pagepagination.New(
  0,
  10,
  pageshared.Asc("name"),
  pageshared.Desc("price"),
)
```

`pageshared.Asc` and `pageshared.Desc` define sort orders for page pagination.

Once a query has populated the total element count, `Next()` and `Prev()` return
the adjacent page request and whether that page exists:

```go
nextPage, hasNext := pageRequest.Next()
if hasNext {
    // Run the query with db.Clauses(nextPage).
}
```

##### Unpaged Requests

If you want to retrieve all records without pagination:

```go
// Create an unpaged request
unpaged := pagepagination.UnPaged()
db.Clauses(unpaged).Find(&products)
```

### Cursor Pagination

#### Cursor Pagination Basic Usage

```go
db, err := gorm.Open(sqlite.Open("file:mem?mode=memory&cache=shared"), &gorm.Config{})
if err != nil {
    panic("failed to connect database")
}
// Initialize GORM with PaGorminator plugin
db.Use(pagorminator.PaGorminator{})

var products []*Product

// Start with a nil cursor value to fetch the first page.
firstPage := cursorpagination.Must(10, cursorpagination.Asc("id", nil))
if err := db.Clauses(firstPage).Find(&products).Error; err != nil {
    // Handle error
}

// Next derives the cursor from the last row returned by the first query.
nextPage, hasNext := firstPage.Next()
if hasNext {
    products = nil
    if err := db.Clauses(nextPage).Find(&products).Error; err != nil {
        // Handle error
    }
}

// Multi-column cursor pagination supports a cursor for each ordered column.
multiColumnPage := cursorpagination.Must(10,
    cursorpagination.Asc("code", nil),
    cursorpagination.Desc("price", nil),
)
```

#### Cursor Pagination Parameters

The pagination needs the following data:

+ `size`: page size, e.g. `10`
+ `cursors`: the cursor values to apply, the column, value and sort direction.

After running a query, `Next()` uses the last returned row
to build the next cursor request;
it reports  no next page when fewer than `size` rows were returned.

The plugin also calculates the total number of elements, excluding the cursor
boundary but respecting other query filters. Use `TotalElements()` to get the
total and whether it has been set.

### Debug Mode

You can enable debug mode to see the SQL queries:

```go
// Enable debug mode
db.Use(pagorminator.PaGorminator{Debug: true})
```

## 🎓Examples

Check the examples in the [./examples](./examples) folder for more detailed usage patterns.

## ❓FAQ

### Is it protected against SQL injection?

Yes, or at least as protected as the GORM framework protects. The plugin/library uses GORM's parameterized
queries to prevent SQL injection. Cursor and sort column names are passed to GORM as structured
columns, and cursor values are bound as parameters. Tests covering these cases are in
`tests/pagination_test.go`.

### Does it work for my database?

The plugin is using internal GORM methods to generate the SQL queries. So in theory, it is supported
if there is a GORM dialect for your database. Nevertheless, we have tests in [./tests/pagination_test.go](./tests/pagination_test.go)
to ensure that the plugin/library works for certain databases.
