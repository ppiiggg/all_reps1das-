package service

import (
	"errors"
	"myapi/internal/model"
	"myapi/internal/repository"
	"gorm.io/gorm"
)

type ArticleService struct {
	repo *repository.ArticleRepo
}

func NewArticleService(repo *repository.ArticleRepo) *ArticleService {
	return &ArticleService{repo: repo}
}

func (s *ArticleService) Create(userID uint, title, content string) (*model.Article, error) {
	article := &model.Article{
		Title:   title,
		Content: content,
		UserID:  userID,
	}
	return article, s.repo.Create(article)
}

func (s *ArticleService) GetByID(id uint) (*model.Article, error) {
	article, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("文章不存在")
		}
		return nil, err
	}
	return article, nil
}

func (s *ArticleService) List(page, size int) ([]model.Article, int64, error) {
	return s.repo.List(page, size)
}

func (s *ArticleService) Update(id, userID uint, title, content string) (*model.Article, error) {
	article, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("文章不存在")
	}
	if article.UserID != userID {
		return nil, errors.New("无权修改此文章")
	}
	article.Title = title
	article.Content = content
	return article, s.repo.Update(article)
}

func (s *ArticleService) Delete(id, userID uint) error {
	article, err := s.repo.FindByID(id)
	if err != nil {
		return errors.New("文章不存在")
	}
	if article.UserID != userID {
		return errors.New("无权删除此文章")
	}
	return s.repo.Delete(id)
}
