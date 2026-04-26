package storage

import "cloud.google.com/go/spanner"

// iterate applies fn to every row and stops the iterator when done. It is a
// thin wrapper over RowIterator.Do that keeps the query methods readable.
func iterate(iter *spanner.RowIterator, fn func(*spanner.Row) error) error {
	return iter.Do(fn)
}
