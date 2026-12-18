package course_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/aksornproject/aksorn-senior-backend-assessment/internal/course"
	"github.com/aksornproject/aksorn-senior-backend-assessment/internal/infra"
)

func openTestConnections(t *testing.T) *infra.Connections {
	t.Helper()

	connections, err := infra.Open(context.Background())
	if err != nil {
		t.Fatalf("open test connections: %v", err)
	}
	t.Cleanup(connections.Close)

	return connections
}

func uniqueTestID(prefix string) string {
	return fmt.Sprintf("%s-%d", prefix, time.Now().UnixNano())
}

// TestRecordAttemptRejectsInvalidInputs verifies that blank IDs, unknown course
// or lesson IDs, and scores outside 0-100 return their specified validation errors.
func TestRecordAttemptRejectsInvalidInputs(t *testing.T) {
	// Given one valid attempt, each case changes one field covered by the
	// supplied validation rules: nonblank IDs, known catalog IDs, or score range.
	service := course.NewService(nil)
	validAttempt := course.Attempt{
		AttemptID: "attempt-001",
		LearnerID: "learner-001",
		CourseID:  course.CourseID,
		LessonID:  "introduction",
		Score:     75,
	}
	tests := []struct {
		name    string
		update  func(*course.Attempt)
		wantErr error
	}{
		{
			name:    "blank attempt ID",
			update:  func(attempt *course.Attempt) { attempt.AttemptID = " \t" },
			wantErr: course.ErrInvalidInput,
		},
		{
			name:    "blank learner ID",
			update:  func(attempt *course.Attempt) { attempt.LearnerID = "" },
			wantErr: course.ErrInvalidInput,
		},
		{
			name:    "blank course ID",
			update:  func(attempt *course.Attempt) { attempt.CourseID = "" },
			wantErr: course.ErrInvalidInput,
		},
		{
			name:    "blank lesson ID",
			update:  func(attempt *course.Attempt) { attempt.LessonID = "" },
			wantErr: course.ErrInvalidInput,
		},
		{
			name:    "unknown course",
			update:  func(attempt *course.Attempt) { attempt.CourseID = "course-missing" },
			wantErr: course.ErrUnknownCourse,
		},
		{
			name:    "unknown lesson",
			update:  func(attempt *course.Attempt) { attempt.LessonID = "lesson-missing" },
			wantErr: course.ErrUnknownLesson,
		},
		{
			name:    "score below zero",
			update:  func(attempt *course.Attempt) { attempt.Score = -1 },
			wantErr: course.ErrInvalidInput,
		},
		{
			name:    "score above one hundred",
			update:  func(attempt *course.Attempt) { attempt.Score = 101 },
			wantErr: course.ErrInvalidInput,
		},
	}

	// When each invalid attempt is submitted, it must fail before storage.
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			attempt := validAttempt
			test.update(&attempt)

			// Then the service returns the expected validation error.
			gotErr := service.RecordAttempt(context.Background(), attempt)
			if !errors.Is(gotErr, test.wantErr) {
				t.Fatalf("RecordAttempt() error = %v, want %v", gotErr, test.wantErr)
			}
		})
	}
}

// TestRecordAttemptStoresAcceptedAttempt verifies that a valid attempt, including
// an optional Challenge attempt, is persisted with all supplied fields.
func TestRecordAttemptStoresAcceptedAttempt(t *testing.T) {
	// Given a valid Challenge attempt (optional lessons accept attempts) and PostgreSQL.
	connections := openTestConnections(t)
	repository := course.NewRepository(connections.Postgres)
	service := course.NewService(repository)
	attempt := course.Attempt{
		AttemptID: uniqueTestID("attempt"),
		LearnerID: uniqueTestID("learner"),
		CourseID:  course.CourseID,
		LessonID:  "challenge",
		Score:     85,
	}

	// When the service records the attempt...
	if err := service.RecordAttempt(context.Background(), attempt); err != nil {
		t.Fatalf("RecordAttempt() error = %v, want nil", err)
	}

	// Then the stored row preserves every accepted field, as required for RecordAttempt.
	attempts, err := repository.List(context.Background(), attempt.LearnerID, attempt.CourseID)
	if err != nil {
		t.Fatalf("List() error = %v, want nil", err)
	}
	if got, want := len(attempts), 1; got != want {
		t.Fatalf("stored attempt count = %d, want %d", got, want)
	}
	if got, want := attempts[0], attempt; got != want {
		t.Fatalf("stored attempt = %#v, want %#v", got, want)
	}
}

// TestProgressDistinguishesNoAttemptsFromZeroScore verifies rule 8: all lessons
// appear with nil scores when unattempted, while a real score of zero stays non-nil.
func TestProgressDistinguishesNoAttemptsFromZeroScore(t *testing.T) {
	// Given a learner with no stored attempts, Rule 8 requires null scores and false pass flags.
	connections := openTestConnections(t)
	service := course.NewService(course.NewRepository(connections.Postgres))
	learnerID := uniqueTestID("learner")

	// When progress is requested before any attempt is recorded...
	progress, err := service.Progress(context.Background(), learnerID, course.CourseID)
	if err != nil {
		t.Fatalf("Progress() with no attempts error = %v, want nil", err)
	}
	// Then all three configured lessons appear, and no required lessons count as passed.
	if got, want := len(progress.Lessons), len(course.FixedCourse().Lessons); got != want {
		t.Fatalf("empty progress lesson count = %d, want %d", got, want)
	}
	if got, want := progress.ProgressPercent, 0; got != want {
		t.Fatalf("empty progress percent = %d, want %d", got, want)
	}
	if got, want := progress.Completed, false; got != want {
		t.Fatalf("empty progress completed = %t, want %t", got, want)
	}
	for _, lesson := range progress.Lessons {
		if got := lesson.BestScore; got != nil {
			t.Fatalf("lesson %q best score = %v, want nil", lesson.LessonID, got)
		}
		if got, want := lesson.Passed, false; got != want {
			t.Fatalf("lesson %q passed = %t, want %t", lesson.LessonID, got, want)
		}
	}

	// Given the same learner records a real score of zero, which is valid input.
	attempt := course.Attempt{
		AttemptID: uniqueTestID("attempt"),
		LearnerID: learnerID,
		CourseID:  course.CourseID,
		LessonID:  "introduction",
		Score:     0,
	}
	if err := service.RecordAttempt(context.Background(), attempt); err != nil {
		t.Fatalf("RecordAttempt() error = %v, want nil", err)
	}

	// When progress is requested again, Rule 8 requires zero to stay distinct from no attempt.
	progress, err = service.Progress(context.Background(), learnerID, course.CourseID)
	if err != nil {
		t.Fatalf("Progress() after zero score error = %v, want nil", err)
	}
	// Then the score is a non-nil pointer to zero and the lesson is not passing.
	introduction := findLessonProgress(t, progress, "introduction")
	if got := introduction.BestScore; got == nil {
		t.Fatal("introduction best score = nil, want pointer to 0")
	} else if got, want := *got, 0; got != want {
		t.Fatalf("introduction best score = %d, want %d", got, want)
	}
	if got, want := introduction.Passed, false; got != want {
		t.Fatalf("introduction passed = %t, want %t", got, want)
	}
}

func findLessonProgress(t *testing.T, progress course.Progress, lessonID string) course.LessonProgress {
	t.Helper()

	for _, lesson := range progress.Lessons {
		if lesson.LessonID == lessonID {
			return lesson
		}
	}
	t.Fatalf("progress does not include lesson %q", lessonID)
	return course.LessonProgress{}
}

// TestProgressUsesBestScoresAndRequiredLessons verifies rules 1-4 and 6: maxima
// survive lower retries, thresholds determine pass status, and optional passes do
// not change the required-lesson percentage or completion.
func TestProgressUsesBestScoresAndRequiredLessons(t *testing.T) {
	// Given multiple attempts, Rule 1 requires the maximum and Rule 3 preserves
	// the earlier passing result after a lower retry. Challenge is optional.
	connections := openTestConnections(t)
	service := course.NewService(course.NewRepository(connections.Postgres))
	learnerID := uniqueTestID("learner")
	attempts := []course.Attempt{
		{AttemptID: uniqueTestID("attempt"), LearnerID: learnerID, CourseID: course.CourseID, LessonID: "introduction", Score: 60},
		{AttemptID: uniqueTestID("attempt"), LearnerID: learnerID, CourseID: course.CourseID, LessonID: "introduction", Score: 25},
		{AttemptID: uniqueTestID("attempt"), LearnerID: learnerID, CourseID: course.CourseID, LessonID: "practice", Score: 69},
		{AttemptID: uniqueTestID("attempt"), LearnerID: learnerID, CourseID: course.CourseID, LessonID: "challenge", Score: 100},
	}
	for _, attempt := range attempts {
		if err := service.RecordAttempt(context.Background(), attempt); err != nil {
			t.Fatalf("RecordAttempt(%q, %d) error = %v, want nil", attempt.LessonID, attempt.Score, err)
		}
	}

	// When progress is requested with Practice at 69, below its threshold of 70...
	progress, err := service.Progress(context.Background(), learnerID, course.CourseID)
	if err != nil {
		t.Fatalf("Progress() error = %v, want nil", err)
	}
	// Then Rule 2 applies each lesson threshold, Rule 6 reports Challenge's own
	// result, and Rule 4 counts only the one passed required lesson (50%).
	introduction := findLessonProgress(t, progress, "introduction")
	if got := introduction.BestScore; got == nil {
		t.Error("introduction best score = nil, want pointer to 60")
	} else if got, want := *got, 60; got != want {
		t.Errorf("introduction best score = %d, want %d", got, want)
	}
	if got, want := introduction.Passed, true; got != want {
		t.Errorf("introduction passed = %t, want %t", got, want)
	}
	practice := findLessonProgress(t, progress, "practice")
	if got := practice.BestScore; got == nil {
		t.Error("practice best score = nil, want pointer to 69")
	} else if got, want := *got, 69; got != want {
		t.Errorf("practice best score = %d, want %d", got, want)
	}
	if got, want := practice.Passed, false; got != want {
		t.Errorf("practice passed = %t, want %t", got, want)
	}
	challenge := findLessonProgress(t, progress, "challenge")
	if got := challenge.BestScore; got == nil {
		t.Error("challenge best score = nil, want pointer to 100")
	} else if got, want := *got, 100; got != want {
		t.Errorf("challenge best score = %d, want %d", got, want)
	}
	if got, want := challenge.Passed, true; got != want {
		t.Errorf("challenge passed = %t, want %t", got, want)
	}
	if got, want := progress.ProgressPercent, 50; got != want {
		t.Errorf("progress percent = %d, want %d", got, want)
	}
	if got, want := progress.Completed, false; got != want {
		t.Errorf("progress completed = %t, want %t", got, want)
	}

	// Given a later Practice score exactly at its passing threshold of 70...
	passingAttempt := course.Attempt{
		AttemptID: uniqueTestID("attempt"),
		LearnerID: learnerID,
		CourseID:  course.CourseID,
		LessonID:  "practice",
		Score:     70,
	}
	if err := service.RecordAttempt(context.Background(), passingAttempt); err != nil {
		t.Fatalf("RecordAttempt() for passing practice score error = %v, want nil", err)
	}

	// When progress is requested after both required lessons have passing best scores...
	progress, err = service.Progress(context.Background(), learnerID, course.CourseID)
	if err != nil {
		t.Fatalf("Progress() after passing both required lessons error = %v, want nil", err)
	}
	// Then Rules 4 and 5 require 100% progress and completion when both required lessons pass.
	practice = findLessonProgress(t, progress, "practice")
	if got := practice.BestScore; got == nil {
		t.Error("practice best score = nil, want pointer to 70")
	} else if got, want := *got, 70; got != want {
		t.Errorf("practice best score = %d, want %d", got, want)
	}
	if got, want := practice.Passed, true; got != want {
		t.Errorf("practice passed = %t, want %t", got, want)
	}
	if got, want := progress.ProgressPercent, 100; got != want {
		t.Errorf("progress percent = %d, want %d", got, want)
	}
	if got, want := progress.Completed, true; got != want {
		t.Errorf("progress completed = %t, want %t", got, want)
	}
}

// TestProgressIsolatesLearners verifies rule 7: one learner's attempts do not
// appear in another learner's progress.
func TestProgressIsolatesLearners(t *testing.T) {
	// Given one learner has a passing attempt and a second learner has none,
	// Rule 7 requires separate progress results.
	connections := openTestConnections(t)
	service := course.NewService(course.NewRepository(connections.Postgres))
	learnerWithAttempt := uniqueTestID("learner")
	learnerWithoutAttempt := uniqueTestID("learner")
	attempt := course.Attempt{
		AttemptID: uniqueTestID("attempt"),
		LearnerID: learnerWithAttempt,
		CourseID:  course.CourseID,
		LessonID:  "introduction",
		Score:     60,
	}
	if err := service.RecordAttempt(context.Background(), attempt); err != nil {
		t.Fatalf("RecordAttempt() error = %v, want nil", err)
	}

	// When the second learner requests progress...
	progress, err := service.Progress(context.Background(), learnerWithoutAttempt, course.CourseID)
	if err != nil {
		t.Fatalf("Progress() for learner without attempts error = %v, want nil", err)
	}
	// Then Rule 7 is satisfied: the second learner has empty progress.
	if got, want := progress.ProgressPercent, 0; got != want {
		t.Fatalf("isolated progress percent = %d, want %d", got, want)
	}
	if got, want := progress.Completed, false; got != want {
		t.Fatalf("isolated progress completed = %t, want %t", got, want)
	}
	for _, lesson := range progress.Lessons {
		if got := lesson.BestScore; got != nil {
			t.Errorf("learner without attempts has lesson %q best score = %v, want nil", lesson.LessonID, got)
		}
		if got, want := lesson.Passed, false; got != want {
			t.Errorf("learner without attempts has lesson %q passed = %t, want %t", lesson.LessonID, got, want)
		}
	}
}

// TestOptionalLessonDoesNotBlockCompletion verifies rules 5 and 6: passing both
// required lessons completes the course even when Challenge is unattempted.
func TestOptionalLessonDoesNotBlockCompletion(t *testing.T) {
	// Given both required lessons pass and Challenge has no attempt, Rules 5 and 6
	// say optional lesson status cannot block completion or lower progress.
	connections := openTestConnections(t)
	service := course.NewService(course.NewRepository(connections.Postgres))
	learnerID := uniqueTestID("learner")
	for _, attempt := range []course.Attempt{
		{AttemptID: uniqueTestID("attempt"), LearnerID: learnerID, CourseID: course.CourseID, LessonID: "introduction", Score: 60},
		{AttemptID: uniqueTestID("attempt"), LearnerID: learnerID, CourseID: course.CourseID, LessonID: "practice", Score: 70},
	} {
		if err := service.RecordAttempt(context.Background(), attempt); err != nil {
			t.Fatalf("RecordAttempt(%q) error = %v, want nil", attempt.LessonID, err)
		}
	}

	// When progress is requested...
	progress, err := service.Progress(context.Background(), learnerID, course.CourseID)
	if err != nil {
		t.Fatalf("Progress() error = %v, want nil", err)
	}
	// Then Challenge remains unpassed with a nil score, while the course is complete.
	challenge := findLessonProgress(t, progress, "challenge")
	if got := challenge.BestScore; got != nil {
		t.Errorf("unattempted challenge best score = %v, want nil", got)
	}
	if got, want := challenge.Passed, false; got != want {
		t.Errorf("unattempted challenge passed = %t, want %t", got, want)
	}
	if got, want := progress.ProgressPercent, 100; got != want {
		t.Errorf("progress percent = %d, want %d", got, want)
	}
	if got, want := progress.Completed, true; got != want {
		t.Errorf("progress completed = %t, want %t", got, want)
	}
}
