# Week 2 — Book Catalog

I use a slice to keep books in the order they were added.
The map tells me where a book is in the slice when I look up its ID.
The map stores positions, so I only keep one copy of each book's data.
When I remove a book, I update the positions of the books that shift.