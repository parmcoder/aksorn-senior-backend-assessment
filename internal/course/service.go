package course

import (
	"context"
	"strings"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// RecordAttempt validates and stores one accepted attempt. Multiple attempts
// for the same learner and lesson are supported, as required by ASSIGNMENT.md.
func (s *Service) RecordAttempt(ctx context.Context, attempt Attempt) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if err := ValidateAttempt(attempt); err != nil {
		return err
	}
	return s.repo.Add(ctx, attempt)
}

// Progress returns all configured lesson results for a learner and course.
// It implements the best-score, passing-threshold, required-lesson, completion,
// learner-isolation, and no-attempt rules in ASSIGNMENT.md.
func (s *Service) Progress(ctx context.Context, learnerID, courseID string) (Progress, error) {
	if err := ctx.Err(); err != nil {
		return Progress{}, err
	}

	if strings.TrimSpace(learnerID) == "" {
		return Progress{}, ErrInvalidInput
	}

	if courseID != CourseID {
		return Progress{}, ErrUnknownCourse
	}

	fixedCourse := FixedCourse()
	attempts, err := s.repo.List(ctx, learnerID, courseID)
	if err != nil {
		return Progress{}, err
	}

	// ASSIGNMENT.md rule 8: initialize every configured lesson so lessons with
	// no attempts stay in the response with a nil score and a false pass flag.
	progress := Progress{
		LearnerID: learnerID,
		CourseID:  courseID,
		Lessons:   make([]LessonProgress, 0, len(fixedCourse.Lessons)),
	}
	lessonIndexes := make(map[string]int, len(fixedCourse.Lessons))
	for _, lesson := range fixedCourse.Lessons {
		lessonIndexes[lesson.ID] = len(progress.Lessons)
		progress.Lessons = append(progress.Lessons, LessonProgress{LessonID: lesson.ID})
	}

	// Rules 1 and 3: keep the highest accepted score for each lesson so a lower
	// later attempt cannot reduce the best score or erase a passing result.
	for _, attempt := range attempts {
		index, ok := lessonIndexes[attempt.LessonID]
		if !ok {
			continue
		}

		lessonProgress := &progress.Lessons[index]
		if lessonProgress.BestScore == nil || attempt.Score > *lessonProgress.BestScore {
			score := attempt.Score
			lessonProgress.BestScore = &score
		}
	}

	var requiredCount, passedRequiredCount int
	progress.Completed = true
	for i, lesson := range fixedCourse.Lessons {
		lessonProgress := &progress.Lessons[i]
		// Rule 2: a lesson passes at or above its configured threshold.
		lessonProgress.Passed = lessonProgress.BestScore != nil && *lessonProgress.BestScore >= lesson.PassingScore

		if lesson.Required {
			// Rules 4-6: only required lessons affect percent and completion;
			// optional lessons still retain their own best score and pass status.
			requiredCount++
			if lessonProgress.Passed {
				passedRequiredCount++
			} else {
				progress.Completed = false
			}
		}
	}

	if requiredCount > 0 {
		progress.ProgressPercent = passedRequiredCount * 100 / requiredCount
	}

	return progress, nil
}
