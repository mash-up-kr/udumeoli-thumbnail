package db

import (
	"context"
	"database/sql"
	"errors"
	"github.com/DATA-DOG/go-sqlmock"
	"testing"
)

func TestPersistedFailureCountAndLimit(t *testing.T) {
	conn, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	database := &Database{db: conn}
	for count := 1; count <= MaxThumbnailFailures; count++ {
		mock.ExpectExec(`UPDATE image SET thumbnail_failure_count = LEAST`).WithArgs(MaxThumbnailFailures, int64(42)).WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectQuery(`SELECT thumbnail_failure_count FROM image`).WithArgs(int64(42)).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(count))
		got, err := database.RecordThumbnailFailure(context.Background(), 42)
		if err != nil || got != count {
			t.Fatalf("failure %d: got %d, %v", count, got, err)
		}
	}
	// A new wrapper reads the same persisted exclusion state after a restart.
	mock.ExpectQuery(`SELECT thumbnail_failure_count FROM image`).WithArgs(int64(42)).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(3))
	count, err := (&Database{db: conn}).ThumbnailFailures(context.Background(), 42)
	if err != nil || count < MaxThumbnailFailures {
		t.Fatalf("excluded state lost: %d, %v", count, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestPendingQueryExcludesFailureLimit(t *testing.T) {
	conn, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	mock.ExpectQuery(`SELECT id FROM image WHERE thumbnail_url IS NULL AND thumbnail_failure_count < :2`).WithArgs(50, MaxThumbnailFailures).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(7))
	ids, err := (&Database{db: conn}).GetPendingThumbnails(context.Background(), 50)
	if err != nil || len(ids) != 1 || ids[0] != 7 {
		t.Fatalf("pending: %v, %v", ids, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestFailureDoesNotRecreateDeletedOrCompletedImage(t *testing.T) {
	conn, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	mock.ExpectExec(`UPDATE image SET thumbnail_failure_count = LEAST`).WithArgs(MaxThumbnailFailures, int64(42)).WillReturnResult(sqlmock.NewResult(0, 0))
	_, err = (&Database{db: conn}).RecordThumbnailFailure(context.Background(), 42)
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected no row, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
