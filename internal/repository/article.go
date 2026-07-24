package repository

import (
	"myapi/internal/model"
	"gorm.io/gorm"
)

type ArticleRepo struct {
	db *gorm.DB
}

func NewArticleRepo(db *gorm.DB) *ArticleRepo {
	return &ArticleRepo{db: db}
}

func (r *ArticleRepo) Create(article *model.Article) error {
	return r.db.Create(article).Error
}

func (r *ArticleRepo) FindByID(id uint) (*model.Article, error) {
	var article model.Article
	err := r.db.Preload("User").First(&article, id).Error
	if err != nil {
		return nil, err
	}
	return &article, nil
}

func (r *ArticleRepo) List(page, size int) ([]model.Article, int64, error) {
	var articles []model.Article
	var total int64
	r.db.Model(&model.Article{}).Count(&total)
	err := r.db.Preload("User").
		Offset((page - 1) * size).Limit(size).
		Order("id DESC").
		Find(&articles).Error
	return articles, total, err
}

func (r *ArticleRepo) Update(article *model.Article) error {
	return r.db.Save(article).Error
}

func (r *ArticleRepo) Delete(id uint) error {
	return r.db.Delete(&model.Article{}, id).Error
}
