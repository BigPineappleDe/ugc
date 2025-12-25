package service

import (
	"fmt"
	"ugc/api/internal/dto"
	"ugc/api/internal/pkg/logger"
	"ugc/api/internal/pkg/utils"
	"ugc/api/internal/repository"
)

/**
 *
 *  User: System
 *  Date: 2025-09-21 23:11:48
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type MessageService struct {
	ugcMessageRepo repository.UgcMessagesRepository
}

func NewMessageService() *MessageService {
	return &MessageService{
		ugcMessageRepo: repository.NewUgcMessagesRepository(), // 初始化仓库
	}
}

// Get 获取通讯录消息
func (s *MessageService) Get(userId int64, params *dto.MessageGetRequest) (interface{}, error) {
	messageList, err := s.ugcMessageRepo.GetList(params.RoomId, params.Page, params.PageSize)
	if err != nil {
		logger.Log.Error(fmt.Sprintf("get message list: %s", err.Error()))
		return nil, fmt.Errorf("message query failed")
	}
	if messageList == nil {
		return nil, nil
	}
	var userIdList []int64
	for _, message := range messageList {
		userIdList = append(userIdList, message.SenderId)
	}
	userMap, err := repository.NewUgcUserRepository().GetUserByIdListMap(userIdList)
	if err != nil {
		logger.Log.Error(fmt.Sprintf("get message list: %s", err.Error()))
		return nil, fmt.Errorf("message query failed")
	}
	// 这一步肯定是有聊天数据的
	go func() {
		err := s.ugcMessageRepo.UpdateStatus(params.RoomId, userId)
		if err != nil {
			logger.Log.Error(fmt.Sprintf("update message status: %s", err.Error()))
		}
	}()
	var data []interface{}
	for _, message := range messageList {
		item, _ := utils.StructToMap(message)
		item["sender"] = userMap[message.SenderId]
		data = append(data, item)
	}
	return data, nil
}

// Send 发送消息
func (s *MessageService) Send(userId int64, input *dto.MessageSendRequest) error {
	if err := s.ugcMessageRepo.Add(input.RoomId, userId, input.Content); err != nil {
		logger.Log.Error(fmt.Sprintf("add message: %s", err.Error()))
		return fmt.Errorf("message add failed")
	}
	// 添加通知内容的业务
	go func() {
		roomMembersRepo := repository.NewUgcRoomMembersRepository()
		member, err := roomMembersRepo.GetReceiver(input.RoomId, userId)
		if err != nil {
			logger.Log.Error(fmt.Sprintf("get room member: %s", err.Error()))
			return
		}
		noticeService := NewNoticesService()
		m := make(map[string]interface{})
		m["user_id"] = userId
		m["message"] = input.Content
		if err := noticeService.Add(member.UserId, "message", input.RoomId, "chat", utils.ToJson(m)); err != nil {
			logger.Log.Error(fmt.Sprintf("add notice: %s", err.Error()))
		}
	}()
	return nil
}

// GetUnreadCount 获取未读消息数量
func (s *MessageService) GetUnreadCount(userId, roomId int64) (int64, error) {
	count, err := s.ugcMessageRepo.GetUnreadCount(roomId, userId)
	if err != nil {
		logger.Log.Error(fmt.Sprintf("get message list: %s", err.Error()))
		return 0, fmt.Errorf("message query failed")
	}
	return count, nil
}

// GetLastContent 获取最后一条消息
func (s *MessageService) GetLastContent(roomId int64) (interface{}, error) {
	content, err := s.ugcMessageRepo.GetLastContent(roomId)
	if err != nil {
		logger.Log.Error(fmt.Sprintf("get message list: %s", err.Error()))
		return nil, fmt.Errorf("message query failed")
	}
	return content, nil
}
