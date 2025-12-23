package biz

import (
	"context"
	"errors"
	"time"

	"helloworld/internal/data/ent"
	"helloworld/internal/data/ent/article"
)

// ArticleUsecase 文章业务逻辑
type ArticleUsecase struct {
	client *ent.Client
}

// NewArticleUsecase 创建文章业务逻辑实例
func NewArticleUsecase(client *ent.Client) *ArticleUsecase {
	return &ArticleUsecase{client: client}
}

// CreateArticle 创建文章
func (uc *ArticleUsecase) CreateArticle(ctx context.Context, input ent.CreateArticleInput) (*ent.Article, error) {
	// 验证输入
	if input.Title == "" {
		return nil, errors.New("文章标题不能为空")
	}
	if input.Content == "" {
		return nil, errors.New("文章内容不能为空")
	}
	if input.AuthorID == 0 {
		return nil, errors.New("作者ID不能为空")
	}

	// 设置默认值
	if input.Status == nil {
		status := article.StatusDraft
		input.Status = &status
	}
	if input.CreatedAt == nil {
		now := time.Now()
		input.CreatedAt = &now
	}
	if input.UpdatedAt == nil {
		now := time.Now()
		input.UpdatedAt = &now
	}

	// 创建文章
	return uc.client.Article.Create().
		SetTitle(input.Title).
		SetContent(input.Content).
		SetNillableSummary(input.Summary).
		SetNillableCoverImage(input.CoverImage).
		SetAuthorID(input.AuthorID).
		SetNillableCategory(input.Category).
		SetTags(input.Tags).
		SetStatus(*input.Status).
		SetNillablePublishedAt(input.PublishedAt).
		SetCreatedAt(*input.CreatedAt).
		SetUpdatedAt(*input.UpdatedAt).
		Save(ctx)
}

// UpdateArticle 更新文章
func (uc *ArticleUsecase) UpdateArticle(ctx context.Context, id int64, input ent.UpdateArticleInput) (*ent.Article, error) {
	// 检查文章是否存在
	_, err := uc.client.Article.Get(ctx, id)
	if err != nil {
		return nil, errors.New("文章不存在")
	}

	// 构建更新
	update := uc.client.Article.UpdateOneID(id)

	if input.Title != nil {
		update.SetTitle(*input.Title)
	}
	if input.Content != nil {
		update.SetContent(*input.Content)
	}
	if input.Summary != nil {
		update.SetSummary(*input.Summary)
	} else if input.ClearSummary {
		update.ClearSummary()
	}
	if input.CoverImage != nil {
		update.SetCoverImage(*input.CoverImage)
	} else if input.ClearCoverImage {
		update.ClearCoverImage()
	}
	if input.Category != nil {
		update.SetCategory(*input.Category)
	} else if input.ClearCategory {
		update.ClearCategory()
	}
	if input.Tags != nil {
		update.SetTags(input.Tags)
	} else if input.ClearTags {
		update.ClearTags()
	}
	if input.Status != nil {
		update.SetStatus(*input.Status)
	}
	if input.PublishedAt != nil {
		update.SetPublishedAt(*input.PublishedAt)
	} else if input.ClearPublishedAt {
		update.ClearPublishedAt()
	}
	if input.AuthorID != nil {
		update.SetAuthorID(*input.AuthorID)
	}

	// 设置更新时间
	update.SetUpdatedAt(time.Now())

	return update.Save(ctx)
}

// DeleteArticle 删除文章（软删除，将状态设置为deleted）
func (uc *ArticleUsecase) DeleteArticle(ctx context.Context, id int64) (bool, error) {
	// 检查文章是否存在
	_, err := uc.client.Article.Get(ctx, id)
	if err != nil {
		return false, errors.New("文章不存在")
	}

	// 软删除：将状态设置为deleted
	_, err = uc.client.Article.UpdateOneID(id).
		SetStatus(article.StatusDeleted).
		SetUpdatedAt(time.Now()).
		Save(ctx)

	if err != nil {
		return false, err
	}

	return true, nil
}

// PublishArticle 发布文章
func (uc *ArticleUsecase) PublishArticle(ctx context.Context, id int64) (*ent.Article, error) {
	// 检查文章是否存在
	art, err := uc.client.Article.Get(ctx, id)
	if err != nil {
		return nil, errors.New("文章不存在")
	}

	// 如果已经是已发布状态，直接返回
	if art.Status == article.StatusPublished {
		return art, nil
	}

	// 发布文章
	return uc.client.Article.UpdateOneID(id).
		SetStatus(article.StatusPublished).
		SetPublishedAt(time.Now()).
		SetUpdatedAt(time.Now()).
		Save(ctx)
}

// UnpublishArticle 取消发布文章
func (uc *ArticleUsecase) UnpublishArticle(ctx context.Context, id int64) (*ent.Article, error) {
	// 检查文章是否存在
	art, err := uc.client.Article.Get(ctx, id)
	if err != nil {
		return nil, errors.New("文章不存在")
	}

	// 如果已经是草稿状态，直接返回
	if art.Status == article.StatusDraft {
		return art, nil
	}

	// 取消发布：将状态设置为草稿，清空发布时间
	return uc.client.Article.UpdateOneID(id).
		SetStatus(article.StatusDraft).
		ClearPublishedAt().
		SetUpdatedAt(time.Now()).
		Save(ctx)
}

// GetArticle 获取文章详情
func (uc *ArticleUsecase) GetArticle(ctx context.Context, id int64) (*ent.Article, error) {
	return uc.client.Article.Get(ctx, id)
}

// GetArticlesByAuthor 获取作者的文章列表
func (uc *ArticleUsecase) GetArticlesByAuthor(ctx context.Context, authorID int64, status *article.Status) ([]*ent.Article, error) {
	query := uc.client.Article.Query().
		Where(article.AuthorID(authorID))

	// 如果指定了状态，则按状态筛选
	if status != nil {
		query = query.Where(article.StatusEQ(*status))
	}

	// 按创建时间倒序排列
	return query.Order(ent.Desc(article.FieldCreatedAt)).
		All(ctx)
}

// ListArticles 获取文章列表（分页）
func (uc *ArticleUsecase) ListArticles(ctx context.Context, page, pageSize int, status *article.Status) ([]*ent.Article, int, error) {
	query := uc.client.Article.Query()

	// 如果指定了状态，则按状态筛选
	if status != nil {
		query = query.Where(article.StatusEQ(*status))
	}

	// 获取总数
	total, err := query.Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	// 计算偏移量
	offset := (page - 1) * pageSize
	if offset < 0 {
		offset = 0
	}

	// 获取分页数据
	articles, err := query.
		Order(ent.Desc(article.FieldCreatedAt)).
		Offset(offset).
		Limit(pageSize).
		All(ctx)

	if err != nil {
		return nil, 0, err
	}

	return articles, total, nil
}
