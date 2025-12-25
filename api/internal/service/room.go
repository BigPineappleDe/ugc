package service

import (
	"fmt"
	"ugc/api/internal/pkg/db"
	"ugc/api/internal/pkg/logger"
	"ugc/api/internal/pkg/utils"
	"ugc/api/internal/repository"

	"github.com/jmoiron/sqlx"
)

/**
 *
 *  User: System
 *  Date: 2025-09-22 17:42:59
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type RoomService struct {
	txManager          *db.TransactionManager
	ugcRoomsRepo       repository.UgcRoomsRepository
	ugcRoomMembersRepo repository.UgcRoomMembersRepository
	ugcUserRepo        repository.UgcUserRepository
}

func NewRoomService() *RoomService {
	return &RoomService{
		txManager:          db.NewTransactionManager("ugc"),
		ugcRoomsRepo:       repository.NewUgcRoomsRepository(), // 初始化仓库
		ugcRoomMembersRepo: repository.NewUgcRoomMembersRepository(),
		ugcUserRepo:        repository.NewUgcUserRepository(),
	}
}

// GetRoom 获取私信房间
func (s *RoomService) GetRoom(sender, receiver int64) (interface{}, error) {
	room, err := s.ugcRoomsRepo.GetRoom(sender, receiver)
	if err != nil {
		logger.Log.Error(fmt.Sprintf("GetRoom error: %v", err))
		return nil, fmt.Errorf("GetRoom error")
	}
	var roomId int64
	if room == nil {
		//空房间
		err2 := s.txManager.WithinTransaction(func(tx *sqlx.Tx) error {
			roomId, err = repository.NewUgcRoomsRepositoryWithTx(tx).Add(sender, receiver)
			if err != nil {
				logger.Log.Error(fmt.Sprintf("add room error: %v", err))
				return fmt.Errorf("add room error")
			}
			if err := repository.NewUgcRoomMembersRepositoryWithTx(tx).Add(roomId, sender, receiver); err != nil {
				logger.Log.Error(fmt.Sprintf("add room member error: %v", err))
				return fmt.Errorf("add room member error")
			}
			return nil
		})
		if err2 != nil {
			logger.Log.Error(fmt.Sprintf("add room error: %v", err2))
			return nil, fmt.Errorf("add room error")
		}
	} else {
		roomId = room.RoomId
	}
	if err := s.ugcRoomsRepo.ReloadLastChatAt(roomId); err != nil {
		logger.Log.Error(fmt.Sprintf("ReloadLastChatAt error: %v", err))
		return nil, fmt.Errorf("ReloadLastChatAt error")
	}
	member, err := s.ugcRoomMembersRepo.GetReceiver(roomId, sender)
	if err != nil {
		logger.Log.Error(fmt.Sprintf("get room member error: %v", err))
		return nil, fmt.Errorf("get room member error")
	}
	user, err := s.ugcUserRepo.GetUserById(member.UserId)
	if err != nil {
		logger.Log.Error(fmt.Sprintf("get user error: %v", err))
		return nil, fmt.Errorf("get user error")
	}
	return user, nil
}

// GetRoomList 获取房间列表
func (s *RoomService) GetRoomList(userId int64) (interface{}, error) {
	roomList, err := s.ugcRoomsRepo.GetRoomList(userId)
	memberList, err := s.ugcRoomMembersRepo.GetReceiverRoom(userId)
	if err != nil {
		logger.Log.Error(fmt.Sprintf("get room list error: %v", err))
		return nil, fmt.Errorf("get room list error")
	}
	var userIdList []int64
	roomMemberMap := make(map[int64]*repository.UgcUser)
	for _, v := range memberList {
		userIdList = append(userIdList, v.UserId)
	}
	userMap, err := s.ugcUserRepo.GetUserByIdListMap(userIdList)
	for _, v := range memberList {
		roomMemberMap[v.RoomId] = userMap[v.UserId]
	}
	var data []interface{}
	for _, v := range roomList {
		item, _ := utils.StructToMap(v)
		item["contact"] = roomMemberMap[v.RoomId]
		data = append(data, item)
	}
	return data, nil
}
