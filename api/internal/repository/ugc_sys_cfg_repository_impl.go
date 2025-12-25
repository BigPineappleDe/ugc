package repository

import (
	"fmt"
	"time"
	"ugc/api/internal/pkg/db"
	"ugc/api/internal/pkg/tables"

	"github.com/jmoiron/sqlx"
)

/**
 *
 *  User: System
 *  Date: 2025-08-17 00:23:25
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type ugcSysCfgRepository struct {
	db        *sqlx.DB
	tableName string
}

func (u ugcSysCfgRepository) GetUserRemind(userId int64) (interface{}, error) {
	// 获取用户的未读数
	var noticeCount int
	if err := u.db.Get(&noticeCount, fmt.Sprintf("select count(0) as total from %s where recipient_id = ? and is_read = ?", tables.UgcNotices), userId, 0); err != nil {
		return nil, err
	}
	// 聊天未读数
	var chatCount int
	quertStr := fmt.Sprintf("select count(t1.id) as total from %s as t1 left join %s as t2 on t1.room_id = t2.room_id where t2.user_id = ? and t1.sender_id != ? and t1.status = ?  ", tables.UgcMessages, tables.UgcRoomMembers)
	if err := u.db.Get(&chatCount, quertStr, userId, userId, 0); err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"notice_count": noticeCount,
		"chat_count":   chatCount,
	}, nil

}

func (u ugcSysCfgRepository) GetDashboard() (interface{}, error) {
	userQueryCountStr := fmt.Sprintf("select count(0) from %s", tables.UgcUser)
	var userQueryCount int
	if err := u.db.Get(&userQueryCount, userQueryCountStr); err != nil {
		return nil, err
	}
	questionQueryCountStr := fmt.Sprintf("select count(0) from %s", tables.UgcQuestions)
	var questionQueryCount int
	if err := u.db.Get(&questionQueryCount, questionQueryCountStr); err != nil {
		return nil, err
	}
	newUserQueryCountStr := fmt.Sprintf("select count(0) from %s where created_at = ?", tables.UgcUser)
	var newUserQueryCount int
	if err := u.db.Get(&newUserQueryCount, newUserQueryCountStr, time.Now().Unix()); err != nil {
		return nil, err
	}
	newQuestionQueryCountStr := fmt.Sprintf("select count(0) from %s  where created_at = ?", tables.UgcQuestions)
	var newQuestionQueryCount int
	if err := u.db.Get(&newQuestionQueryCount, newQuestionQueryCountStr, time.Now().Unix()); err != nil {
		return nil, err
	}
	// 待审核文章
	var auditQuestionQueryCount int
	auditQuestionQueryCountStr := fmt.Sprintf("select count(0) from %s where status = ? and draft = 0 and deleted =0", tables.UgcQuestions)
	if err := u.db.Get(&auditQuestionQueryCount, auditQuestionQueryCountStr, 0); err != nil {
		return nil, err
	}
	// 审核人的数量排序
	var auditquestion []struct {
		Username string `db:"username" json:"username"`
		Count    int    `db:"total" json:"total"`
	}
	auditquestionQueryStr := fmt.Sprintf("select t2.username,count(t1.question_id) as total from %s as t1 left join %s as t2 on t1.auditor_id = t2.user_id where t1.status != 0 and t1.draft = 0 and t1.deleted = 0 and t1.auditor_id>0 group by t1.auditor_id order by total desc limit 3", tables.UgcQuestions, tables.UgcUser)
	if err := u.db.Select(&auditquestion, auditquestionQueryStr); err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"user_query_count":            userQueryCount,
		"question_query_count":        questionQueryCount,
		"new_user_query_count":        newUserQueryCount,
		"new_question_query_count":    newQuestionQueryCount,
		"audit_question_query_count":  auditQuestionQueryCount,
		"audit_question_member_count": auditquestion,
	}, nil
}

func NewUgcSysCfgRepository() UgcSysCfgRepository {
	return &ugcSysCfgRepository{
		db:        db.GetDB("ugc"),
		tableName: tables.UgcSysCfg,
	}
}
