package scheduler

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockSaver struct {
	mock.Mock
}

func (m *mockSaver) SaveDaily(ctx context.Context, day time.Time) error {
	args := m.Called(ctx, day)

	return args.Error(0)
}

type mockClock struct {
	mock.Mock
}

func (m *mockClock) Now() time.Time {
	args := m.Called()

	if t, ok := args.Get(0).(time.Time); ok {
		return t
	}

	return time.Time{}
}

func (m *mockClock) Location() *time.Location {
	args := m.Called()

	if loc, ok := args.Get(0).(*time.Location); ok {
		return loc
	}

	return nil
}

func TestStartDaily_Success(t *testing.T) {
	t.Parallel()

	loc, err := time.LoadLocation("Europe/Moscow")
	assert.NoError(t, err)

	timeNow := time.Date(2025, 8, 10, 9, 59, 30, 0, loc)

	mockClock := new(mockClock)
	mockSaver := new(mockSaver)

	mockClock.On("Now").Return(timeNow)
	mockClock.On("Location").Return(loc)

	mockSaver.On("SaveDaily", mock.Anything, mock.Anything).Return(nil)

	log := slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{}))

	c, entryID, err := StartDaily(context.Background(), log, mockSaver, mockClock)

	assert.NoError(t, err)

	defer c.Stop()

	c.Entry(entryID).Job.Run()

	mockSaver.AssertExpectations(t)
}

func TestStartDaily_Fail(t *testing.T) {
	t.Parallel()

	loc, err := time.LoadLocation("Europe/Moscow")
	assert.NoError(t, err)

	timeNow := time.Date(2025, 8, 10, 9, 59, 30, 0, loc)

	mockClock := new(mockClock)
	mockSaver := new(mockSaver)

	mockClock.On("Now").Return(timeNow)
	mockClock.On("Location").Return(loc)

	mockSaver.On("SaveDaily", mock.Anything, mock.Anything).Return(errors.New("some error"))

	log := slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{}))

	c, entryID, err := StartDaily(context.Background(), log, mockSaver, mockClock)

	assert.NoError(t, err)

	defer c.Stop()

	c.Entry(entryID).Job.Run()

	mockSaver.AssertExpectations(t)
}
