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
 *  Date: 2025-10-14 14:10:41
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type AuditService struct {
	txManager    *db.TransactionManager
	ugcAuditRepo repository.UgcAuditRepository
	ugcUserRepo  repository.UgcUserRepository
}

func NewAuditService() *AuditService {
	return &AuditService{
		txManager:    db.NewTransactionManager("ugc"),
		ugcAuditRepo: repository.NewUgcAuditRepository(), // 初始化仓库
		ugcUserRepo:  repository.NewUgcUserRepository(),
	}
}

// GetList 获取列表
func (s *AuditService) GetList(input *dto.AuditGetListRequest) (interface{}, error) {
	list, total, err := s.ugcAuditRepo.Get(input)
	if err != nil {
		logger.Log.Error(fmt.Sprintf("get audit list: %s", err.Error()))
		return nil, fmt.Errorf("get audit list error")
	}
	var userIdList []int64
	for _, v := range *list {
		userIdList = append(userIdList, v.SubmitterId)
		if v.BusinessType == "report_user" {
			userIdList = append(userIdList, v.BusinessId)
		}
	}
	userList, err := s.ugcUserRepo.GetUserByIdListMap(userIdList)

	var data []interface{}
	for _, val := range *list {
		item, _ := utils.StructToMap(val)
		if val.ExtraData != nil {
			extraData, _ := utils.JSONToStruct[map[string]interface{}](*val.ExtraData)
			item["extra_data"] = extraData
		}
		user := userList[val.SubmitterId]
		item["submitter"] = map[string]interface{}{
			"user_id":    user.UserId,
			"username":   user.Username,
			"avatar_url": user.AvatarUrl,
		}
		if val.BusinessType == "report_user" {
			respondent := userList[val.BusinessId]
			item["respondent"] = map[string]interface{}{
				"user_id":    respondent.UserId,
				"username":   respondent.Username,
				"avatar_url": respondent.AvatarUrl,
			}
		}
		data = append(data, item)
	}

	m := make(map[string]interface{})
	m["list"] = data
	m["count"] = total
	return m, nil
}

func (s *AuditService) Submit(userId int64, input *dto.AuditSubmitRequest) error {
	err := s.txManager.WithinTransaction(func(tx *sqlx.Tx) error {

		auditRepo := repository.NewUgcAuditRepositoryTx(tx)
		auditRecordRepo := repository.NewUgcAuditRecordRepositoryTx(tx)
		noticeService := NewNoticesService()

		audit, err := s.ugcAuditRepo.GetById(input.AuditId)
		if err != nil {
			logger.Log.Error(fmt.Sprintf("get audit: %s", err.Error()))
			return fmt.Errorf("get audit error")
		}
		// 更新审核单
		if err := auditRepo.Update(input.AuditId, input.Action, time.Now().Unix()); err != nil {
			logger.Log.Error(fmt.Sprintf("update audit: %s", err.Error()))
			return fmt.Errorf("update audit error")
		}
		// 增加审核记录
		if err := auditRecordRepo.Add(&repository.UgcAuditRecord{
			AuditId:   input.AuditId,
			Action:    input.Action,
			Comment:   input.Comment,
			AuditorId: userId,
		}); err != nil {
			logger.Log.Error(fmt.Sprintf("add audit record: %s", err.Error()))
			return fmt.Errorf("add audit record error")
		}
		// 修改业务表状态

		if audit.BusinessType == "questions" || audit.BusinessType == "report_questions" {
			// 修改文章
			questionRepo := repository.NewUgcQuestionsRepositoryWithTx(tx)
			if err := questionRepo.UpdateStatus(audit.BusinessId, input.Action); err != nil {
				logger.Log.Error(fmt.Sprintf("update question: %s", err.Error()))
				return fmt.Errorf("update question error")
			}
		}
		if audit.BusinessType == "feedback" {
			feedbackRepo := repository.NewUgcFeedbackRepositoryTx(tx)
			// 修改反馈
			if err = feedbackRepo.Update(audit.BusinessId, input.Action); err != nil {
				logger.Log.Error(fmt.Sprintf("update feedback: %s", err.Error()))
				return fmt.Errorf("update feedback error")
			}
		}
		if audit.BusinessType == "report_user" {
			userRepo := repository.NewUgcUserRepositoryTx(tx)

			var str string
			// 警告
			if input.Action == 1 {
				str = "violation_count=violation_count+1"
			}
			if input.Action == 2 {
				str = "status=0"
			}
			if input.Action == 3 {
				str = "observer=1"
			}
			// 修改反馈
			if err = userRepo.EditUserStatus(userId, str); err != nil {
				logger.Log.Error(fmt.Sprintf("update user: %s", err.Error()))
				return fmt.Errorf("update user error")
			}
		}

		// 发布用户通知
		extraData, _ := utils.JSONToStruct[map[string]interface{}](*audit.ExtraData)
		first := extraData["content"]
		if extraData["title"] != nil {
			first = extraData["title"]
		}
		str := "Pass"
		if audit.BusinessType == "report_user" {
			if input.Action == 1 {
				str = "Warn"
			}
			if input.Action == 2 {
				str = "Ban"
			}
			if input.Action == 3 {
				str = "Observed"
			}
		} else {
			if input.Action == 2 {
				str = "Overruled"
			}
		}
		next := fmt.Sprintf("%s - %s", str, input.Comment)
		comment := fmt.Sprintf("Your submission [%s] has been reviewed and the result is [%s]", first, next)
		m := make(map[string]interface{})
		m["message"] = comment
		m["user_id"] = userId
		if err := noticeService.Add(audit.SubmitterId, audit.BusinessType, audit.BusinessId, "system", utils.ToJson(m)); err != nil {
			logger.Log.Error(fmt.Sprintf("add notice: %s", err.Error()))
			return fmt.Errorf("add notice error")
		}
		return nil
	})
	return err
}

func (s *AuditService) Add(userId int64, input *dto.AuditAddRequest) error {
	m := make(map[string]interface{})
	m["content"] = input.Comment
	jsonStr := utils.ToJson(m)
	return s.ugcAuditRepo.Add(&repository.UgcAudit{
		OrderNumber:  utils.GetOrderNumber(),
		ExtraData:    &jsonStr,
		BusinessType: input.BusinessType,
		BusinessId:   input.BusinessId,
		SubmitterId:  userId,
		SubmitAt:     time.Now().Unix(),
	})
}

func (s *AuditService) GetBusiness(input *dto.AuditGetBusinessRequest) (interface{}, error) {
	result, err := s.ugcAuditRepo.GetBusiness(input.BusinessId, input.BusinessType)
	if err != nil {
		logger.Log.Error(fmt.Sprintf("get audit business: %s", err.Error()))
		return nil, fmt.Errorf("get audit business error")
	}
	if result == nil {
		return nil, nil
	}
	var userIdList []int64
	for _, v := range result {
		userIdList = append(userIdList, v.SubmitterId)
	}
	userList, err := s.ugcUserRepo.GetUserByIdListMap(userIdList)

	var data []interface{}
	for _, val := range result {
		item, _ := utils.StructToMap(val)
		if val.ExtraData != nil {
			extraData, _ := utils.JSONToStruct[map[string]interface{}](*val.ExtraData)
			item["extra_data"] = extraData
		}
		item["submit_at"] = time.Unix(val.SubmitAt, 0).Format("2006-01-02 15:04")
		user := userList[val.SubmitterId]
		item["submitter"] = map[string]interface{}{
			"user_id":    user.UserId,
			"username":   user.Username,
			"avatar_url": user.AvatarUrl,
		}
		data = append(data, item)
	}

	return data, nil

}
