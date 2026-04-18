package media

import (
	"context"

	"github.com/jmoiron/sqlx"
)

type File struct {
	ID       int64  `db:"id"`
	URL      string `db:"url"`
	Filename string `db:"filename"`
	Ext      string `db:"ext"`
	Size     int64  `db:"size"`
}

type Repository struct {
	db *sqlx.DB
}

func New(db *sqlx.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Insert(ctx context.Context, file File) (File, error) {
	query := `
		insert into media.media (
			url,
			filename,
			ext,
			size
		) values (
			$1,
			$2,
			$3,
			$4
		)
		returning id, url, filename, ext, size
	`

	err := r.db.GetContext(ctx, &file, query, file.URL, file.Filename, file.Ext, file.Size)
	return file, err
}
