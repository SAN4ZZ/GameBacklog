package publisher

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/segmentio/kafka-go"
)

type fakeWriter struct {
	data string
	err  error
}

func (w *fakeWriter) WriteMessages(_ context.Context, messages ...kafka.Message) error {
	w.data = string(messages[0].Value)
	return w.err
}

func TestSendNextRetriesAfterFailure(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	const data = `{"Version":7}`
	writer := &fakeWriter{}
	for _, failure := range []error{context.DeadlineExceeded, nil} {
		mock.ExpectQuery("select id").WillReturnRows(sqlmock.NewRows([]string{"id", "event"}).AddRow(7, data))
		if failure == nil {
			mock.ExpectExec("delete from outbox").WithArgs(int64(7)).WillReturnResult(sqlmock.NewResult(0, 1))
		}
		writer.data, writer.err = "", failure
		if err := sendNext(db, writer); err != failure || writer.data != data {
			t.Fatalf("sendNext: data=%q, err=%v", writer.data, err)
		}
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
