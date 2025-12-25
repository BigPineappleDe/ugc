package service

import (
	"fmt"
	"time"
	"ugc/api/internal/dto"
	"ugc/api/internal/pkg/db"
	"ugc/api/internal/pkg/logger"
	"ugc/api/internal/pkg/utils"
	"ugc/api/internal/repository"

	"github.com/jmoiron/sqlx"
)

/**
 *
 *  User: System
 *  Date: 2025-09-14 12:25:18
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type FeedbackService struct {
	txManager         *db.TransactionManager
	ugcFeedbackRepo   repository.UgcFeedbackRepository
	ugcUserRepo       repository.UgcUserRepository
	ugcOperLoggerRepo repository.UgcOperLoggerRepository
}

func NewFeedbackService() *FeedbackService {
	return &FeedbackService{
		txManager:         db.NewTransactionManager("ugc"),
		ugcFeedbackRepo:   repository.NewUgcFeedbackRepository(), // 初始化仓库
		ugcUserRepo:       repository.NewUgcUserRepository(),
		ugcOperLoggerRepo: repository.NewUgcOperLoggerRepository(),
	}
}

// Add 提交反馈
func (s *FeedbackService) Add(userId int64, content string) error {
	err := s.txManager.WithinTransaction(func(tx *sqlx.Tx) error {
		ugcFeedbackRepo := repository.NewUgcFeedbackRepositoryTx(tx)
		auditRepo := repository.NewUgcAuditRepositoryTx(tx)

		feedbackId, err := ugcFeedbackRepo.Add(userId, content)
		if err != nil {
			return err
		}
		// 都有了，肯定要给一次审核的流程
		extraData := struct {
			Content string `json:"content"`
		}{
			Content: content,
		}
		extraDataJson := utils.ToJson(extraData)
		err = auditRepo.Add(&repository.UgcAudit{
			OrderNumber:  utils.GetOrderNumber(),
			ExtraData:    &extraDataJson,
			BusinessType: "feedback",
			BusinessId:   feedbackId,
			SubmitterId:  userId,
			Status:       0,
			SubmitAt:     time.Now().Unix(),
		})
		if err != nil {
			logger.Log.Error(fmt.Sprintf("add audit: %s", err.Error()))
			return fmt.Errorf("article audit addition failed")
		}
		return nil
	})
	return err
}

// List 获取反馈列表
func (s *FeedbackService) List(userId int64, input *dto.FeedbackListRequest) (interface{}, error) {
	result, count, err := s.ugcFeedbackRepo.GetList(input.Page, input.PageSize, input.Status)
	if err != nil {
		logger.Log.Error(fmt.Sprintf("get feedback list: %s", err.Error()))
		return nil, fmt.Errorf("get feedback list failed")
	}
	m := map[string]interface{}{
		"list":  nil,
		"total": 0,
	}
	if count == 0 {
		return m, err
	}
	var userIdList []int64
	for _, v := range result {
		userIdList = append(userIdList, v.UserId)
	}
	userInfoMap, err := s.ugcUserRepo.GetUserByIdListMap(userIdList)
	var data []interface{}
	for _, v := range result {
		item, _ := utils.StructToMap(v)
		item["author"] = userInfoMap[v.UserId]
		item["created_at"] = time.Unix(v.CreatedAt, 0).Format("2006-01-02 15:04:05")
		data = append(data, item)
	}
	m["list"] = data
	m["total"] = count
	return m, nil
}

// EditStatus 修改反馈状态
func (s *FeedbackService) EditStatus(userId, feedbackId int64, status int) error {
	if err := s.ugcFeedbackRepo.Update(feedbackId, status); err != nil {
		logger.Log.Error(fmt.Sprintf("update feedback: %s", err.Error()))
		return fmt.Errorf("update feedback error")
	}
	go func() {
		action := "edit"
		desc := "feedback Processed."
		s.ugcOperLoggerRepo.Add(userId, feedbackId, "ugc_feedback", &action, &desc)
	}()
	return nil
}
