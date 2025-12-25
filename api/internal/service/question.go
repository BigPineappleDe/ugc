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
 *  Date: 2025-08-21 22:20:56
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type QuestionService struct {
	txManager              *db.TransactionManager
	questionRepo           repository.UgcQuestionsRepository
	userRepo               repository.UgcUserRepository
	questionTagsRepo       repository.UgcQuestionTagsRepository
	tagsRepo               repository.UgcTagsRepository
	questionLikeRepo       repository.UgcQuestionLikeRepository
	questionCategoriesRepo repository.UgcQuestionCategoriesRepository
	questionCollectionRepo repository.UgcQuestionCollectionRepository
	answerRepot            repository.UgcAnswersRepository
	categoryRepo           repository.UgcCategoriesRepository
	auditRepo              repository.UgcAuditRepository
	operLoggerRepo         repository.UgcOperLoggerRepository
}

func NewQuestionService() *QuestionService {
	return &QuestionService{
		txManager:              db.NewTransactionManager("ugc"),
		questionRepo:           repository.NewUgcQuestionsRepository(),
		userRepo:               repository.NewUgcUserRepository(),
		questionTagsRepo:       repository.NewUgcQuestionTagsRepository(),
		tagsRepo:               repository.NewUgcTagsRepository(),
		questionLikeRepo:       repository.NewUgcQuestionLikeRepository(),
		questionCategoriesRepo: repository.NewUgcQuestionCategoriesRepository(),
		questionCollectionRepo: repository.NewUgcQuestionCollectionRepository(),
		answerRepot:            repository.NewUgcAnswersRepository(),
		categoryRepo:           repository.NewUgcCategoriesRepository(),
		auditRepo:              repository.NewUgcAuditRepository(),
		operLoggerRepo:         repository.NewUgcOperLoggerRepository(),
	}
}

// 获取文章的标准模版
func (s *QuestionService) getModelArticles(userId int64, list *[]repository.UgcQuestions) (interface{}, error) {
	if list == nil || len(*list) == 0 {
		return nil, nil
	}
	var idList []int64
	var userIdList []int64
	for _, v := range *list {
		idList = append(idList, v.QuestionId)
		userIdList = append(userIdList, v.AuthorId)
	}

	// 并行处理多个独立的数据库查询操作
	var (
		likeMap                                  map[int64]*repository.UgcQuestionLike
		likeCountMap                             map[int64]int
		answerCountMap                           map[int64]int
		collectionMap                            map[int64]*repository.UgcQuestionCollection
		userMap                                  map[int64]*repository.UgcUser
		categoryMap                              map[int64]*repository.UgcCategories
		questionCategoryMap                      map[int64]int64
		err1, err2, err3, err4, err5, err6, err7 error
	)

	// 使用goroutines并行执行独立的查询操作
	done := make(chan bool, 7)

	go func() {
		likeMap, err1 = s.questionLikeRepo.UserGetLikeMap(userId, idList)
		done <- true
	}()

	go func() {
		likeCountMap, err2 = s.questionLikeRepo.GetLikeCount(idList)
		done <- true
	}()

	go func() {
		answerCountMap, err3 = s.answerRepot.GetCount(idList)
		done <- true
	}()

	go func() {
		collectionMap, err4 = s.questionCollectionRepo.UserGetCollectionMap(userId, idList)
		done <- true
	}()

	go func() {
		userMap, err5 = s.userRepo.GetUserByIdListMap(userIdList)
		done <- true
	}()

	go func() {
		categoryMap, err6 = s.categoryRepo.GetMap()
		done <- true
	}()

	go func() {
		questionCategoryMap, err7 = s.questionCategoriesRepo.GetByIdMap(idList)
		done <- true
	}()

	// 等待所有goroutines完成
	for i := 0; i < 7; i++ {
		<-done
	}

	// 检查是否有错误发生
	if err1 != nil {
		logger.Log.Error(fmt.Sprintf("get question like list: %s", err1.Error()))
		return nil, fmt.Errorf("3.article query failed2")
	}
	if err2 != nil {
		logger.Log.Error(fmt.Sprintf("get question like list: %s", err2.Error()))
		return nil, fmt.Errorf("4.article query failed3")
	}
	if err3 != nil {
		logger.Log.Error(fmt.Sprintf("get question like list: %s", err3.Error()))
		return nil, fmt.Errorf("4.article query failed3")
	}
	if err4 != nil {
		logger.Log.Error(fmt.Sprintf("get question collection list: %s", err4.Error()))
		return nil, fmt.Errorf("5.article query failed4")
	}
	if err5 != nil {
		logger.Log.Error(fmt.Sprintf("get user list: %s", err5.Error()))
		// 不中断执行，继续处理
	}
	if err6 != nil {
		logger.Log.Error(fmt.Sprintf("get category map: %s", err6.Error()))
		// 不中断执行，继续处理
	}
	if err7 != nil {
		logger.Log.Error(fmt.Sprintf("get question category map: %s", err7.Error()))
		// 不中断执行，继续处理
	}

	// 构建返回数据
	var data []interface{}
	for _, v := range *list {
		item, _ := utils.StructToMap(v)
		if v.Banner != nil {
			item["banner"] = v.Banner
		}
		// 增加空值检查
		if userMap[v.AuthorId] != nil {
			item["author_username"] = userMap[v.AuthorId].Username
			item["author_avatar_url"] = userMap[v.AuthorId].AvatarUrl
		} else {
			item["author_username"] = ""
			item["author_avatar_url"] = ""
		}
		if v.ZipContent != nil {
			item["text_content"] = v.ZipContent
		}
		if likeMap[v.QuestionId] != nil {
			item["is_like"] = 1
		} else {
			item["is_like"] = 0
		}
		if collectionMap[v.QuestionId] != nil {
			item["is_collect"] = 1
		} else {
			item["is_collect"] = 0
		}
		item["like_count"] = likeCountMap[v.QuestionId]
		item["answer_count"] = answerCountMap[v.QuestionId]
		item["category"] = categoryMap[questionCategoryMap[v.QuestionId]]
		data = append(data, item)
	}
	return data, nil
}

// Add 添加文章
func (s *QuestionService) Add(input *dto.QuestionAddRequest, userId int64) (int64, error) {
	//文章
	imgSrc, _ := utils.ExtractImgSrc(input.Content)
	sliceContent := utils.SliceString(utils.StripHTMLTags(input.Content), 300)
	var question repository.UgcQuestions
	if input.QuestionId == 0 {
		question = repository.UgcQuestions{
			Title:      input.Title,
			ZipContent: &sliceContent,
			Banner:     &imgSrc,
			Content:    input.Content,
			AuthorId:   userId,
			Draft:      input.IsDraft,
			Status:     0,
			Deleted:    0,
			CreatedAt:  time.Now().Unix(),
			UpdatedAt:  time.Now().Unix(),
		}
	} else {
		question = repository.UgcQuestions{
			QuestionId: input.QuestionId,
			Title:      input.Title,
			ZipContent: &sliceContent,
			Banner:     &imgSrc,
			Content:    input.Content,
			AuthorId:   userId,
			Draft:      input.IsDraft,
			UpdatedAt:  time.Now().Unix(),
		}
	}
	err := s.txManager.WithinTransaction(func(tx *sqlx.Tx) error {
		questionsRepo := repository.NewUgcQuestionsRepositoryWithTx(tx)
		questionTagsRepo := repository.NewUgcQuestionTagsRepositoryWithTx(tx)
		tagsRepo := repository.NewUgcTagsRepositoryWithTx(tx)
		questionCategoriesRepo := repository.NewUgcQuestionCategoriesRepositoryWithTx(tx)
		auditRepo := repository.NewUgcAuditRepositoryTx(tx)
		if question.QuestionId > 0 {
			//更新文章
			if err := questionsRepo.Edit(&question); err != nil {
				logger.Log.Error(fmt.Sprintf("add question: %s", err.Error()))
				return fmt.Errorf("article addition failed")
			}
			question.QuestionId = input.QuestionId
			//销毁类目
			if err := questionCategoriesRepo.Del(question.QuestionId); err != nil {
				logger.Log.Error(fmt.Sprintf("del question categories: %s", err.Error()))
				return fmt.Errorf("article category destruction failed")
			}
			//销毁标签
			if err := questionTagsRepo.Del(question.QuestionId); err != nil {
				logger.Log.Error(fmt.Sprintf("del question tags: %s", err.Error()))
				return fmt.Errorf("article tag destruction failed")
			}
		} else {
			//插入文章
			if err := questionsRepo.Add(&question); err != nil {
				logger.Log.Error(fmt.Sprintf("add question: %s", err.Error()))
				return fmt.Errorf("article addition failed")
			}
		}
		//插入文章类目
		if err := questionCategoriesRepo.Add(question.QuestionId, input.CategoryId); err != nil {
			logger.Log.Error(fmt.Sprintf("add question categories: %s", err.Error()))
			return fmt.Errorf("article category addition failed")
		}
		//插入文章标签
		for _, tagName := range input.Tags {
			tagId, err := tagsRepo.Add(tagName, userId)
			if err != nil {
				logger.Log.Error(fmt.Sprintf("add tags: %s", err.Error()))
				return fmt.Errorf("article tag addition failed")
			}
			if err := questionTagsRepo.Add(question.QuestionId, tagId); err != nil {
				logger.Log.Error(fmt.Sprintf("add question tags: %s", err.Error()))
				return fmt.Errorf("article tag addition failed")
			}
		}
		// 都有了，肯定要给一次审核的流程
		extraData := struct {
			Title   string `json:"title"`
			Content string `json:"content"`
		}{
			Title:   question.Title,
			Content: question.Content,
		}
		extraDataJson := utils.ToJson(extraData)
		err := auditRepo.Add(&repository.UgcAudit{
			OrderNumber:  utils.GetOrderNumber(),
			ExtraData:    &extraDataJson,
			BusinessType: "questions",
			BusinessId:   question.QuestionId,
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
	return question.QuestionId, err
}

// Get 获取文章详情
func (s *QuestionService) Get(userId, questionId int64, isShowContent int) (interface{}, error) {
	m := make(map[string]interface{})
	// 并行处理独立的数据库查询操作
	var (
		question         *repository.UgcQuestions
		user             *repository.UgcUser
		tags             []repository.UgcQuestionTags
		err1, err2, err3 error
	)

	if isShowContent == 1 {
		question, err1 = s.questionRepo.Get(questionId, true)
		if err1 != nil {
			logger.Log.Error(fmt.Sprintf("get question: %s", err1.Error()))
			return nil, fmt.Errorf("article query failed")
		}
		return question.Content, nil
	}

	// 获取文章内容
	question, err1 = s.questionRepo.Get(questionId, false)
	// 检查关键查询错误
	if err1 != nil {
		logger.Log.Error(fmt.Sprintf("get question: %s", err1.Error()))
		return nil, fmt.Errorf("article query failed")
	}

	// 使用goroutines并行执行独立的查询操作
	done := make(chan bool, 2)

	// 更新浏览量（异步执行，不阻塞主流程）
	go func() {
		if err := s.questionRepo.UpdateViewCount(questionId); err != nil {
			logger.Log.Error(fmt.Sprintf("update question view count: %s", err.Error()))
		}
		done <- true
	}()
	// 获取文章标签
	go func() {
		tags, err2 = s.questionTagsRepo.Get(questionId)
		done <- true
	}()

	// 等待关键查询完成
	for i := 0; i < 1; i++ {
		<-done
	}
	// 添加空值检查
	if question == nil {
		logger.Log.Error("question not found")
		return nil, fmt.Errorf("article not found")
	}
	if err2 != nil {
		logger.Log.Error(fmt.Sprintf("get tags: %s", err2.Error()))
		return nil, fmt.Errorf("article query failed")
	}

	// 设置基础信息
	m["banner"] = question.Banner
	m["text_content"] = question.Content
	m["text_title"] = utils.StripHTMLTags(question.Title)
	m["detail"] = question

	// 获取文章发布人（依赖question结果）
	user, err3 = s.userRepo.GetUserById(question.AuthorId)
	if err3 != nil {
		logger.Log.Error(fmt.Sprintf("get user: %s", err3.Error()))
		return nil, fmt.Errorf("article query failed")
	}
	m["user"] = user

	// 处理标签数据
	if len(tags) > 0 {
		tagsList := make([]int64, 0, len(tags)) // 预分配容量
		for _, tag := range tags {
			tagsList = append(tagsList, tag.TagId)
		}
		tagList, err := s.tagsRepo.GetByIdList(tagsList)
		if err != nil {
			logger.Log.Error(fmt.Sprintf("get tags: %s", err.Error()))
			return nil, fmt.Errorf("article query failed")
		}
		m["tags"] = tagList
	}

	// 获取分类信息
	categoryMap, err := s.categoryRepo.GetMap()
	if err != nil {
		logger.Log.Error(fmt.Sprintf("get category map: %s", err.Error()))
		// 不中断执行，继续处理
	}

	questionCategoryMap, err := s.questionCategoriesRepo.GetByIdMap([]int64{questionId})
	if err != nil {
		logger.Log.Error(fmt.Sprintf("get question category map: %s", err.Error()))
		// 不中断执行，继续处理
	}
	m["category"] = categoryMap[questionCategoryMap[questionId]]

	// 并行获取点赞、回答、收藏等统计数据
	var (
		likeMap                map[int64]*repository.UgcQuestionLike
		likeCountMap           map[int64]int
		answerCountMap         map[int64]int
		collectionMap          map[int64]*repository.UgcQuestionCollection
		err4, err5, err6, err7 error
	)

	statDone := make(chan bool, 4)

	go func() {
		likeMap, err4 = s.questionLikeRepo.UserGetLikeMap(userId, []int64{questionId})
		statDone <- true
	}()

	go func() {
		likeCountMap, err5 = s.questionLikeRepo.GetLikeCount([]int64{questionId})
		statDone <- true
	}()

	go func() {
		answerCountMap, err6 = s.answerRepot.GetCount([]int64{questionId})
		statDone <- true
	}()

	go func() {
		collectionMap, err7 = s.questionCollectionRepo.UserGetCollectionMap(userId, []int64{questionId})
		statDone <- true
	}()

	// 等待统计查询完成
	for i := 0; i < 4; i++ {
		<-statDone
	}

	// 检查统计查询错误
	if err4 != nil {
		logger.Log.Error(fmt.Sprintf("get question like list: %s", err4.Error()))
		return nil, fmt.Errorf("3.article query failed2")
	}
	if err5 != nil {
		logger.Log.Error(fmt.Sprintf("get question like list: %s", err5.Error()))
		return nil, fmt.Errorf("4.article query failed3")
	}
	if err6 != nil {
		logger.Log.Error(fmt.Sprintf("get question like list: %s", err6.Error()))
		return nil, fmt.Errorf("4.article query failed3")
	}
	if err7 != nil {
		logger.Log.Error(fmt.Sprintf("get question collection list: %s", err7.Error()))
		return nil, fmt.Errorf("5.article query failed4")
	}

	// 设置统计数据
	if likeMap[questionId] != nil {
		m["is_like"] = 1
	} else {
		m["is_like"] = 0
	}
	if collectionMap[questionId] != nil {
		m["is_collect"] = 1
	} else {
		m["is_collect"] = 0
	}
	m["like_count"] = likeCountMap[questionId]
	m["answer_count"] = answerCountMap[questionId]

	// 等待剩余的异步任务完成
	<-done

	return m, nil
}

// GetList 获取文章列表
func (s *QuestionService) GetList(userId int64, input *dto.QuestionGetListRequest) (interface{}, error) {
	orderStr := "created_at ASC"
	if input.Type == "latest" {
		orderStr = "created_at DESC"
	}
	list, count, err := s.questionRepo.List(input, orderStr, input.Page, input.PageSize, userId)
	if err != nil {
		logger.Log.Error(fmt.Sprintf("get question list: %s", err.Error()))
		return nil, fmt.Errorf("2.article query failed")
	}
	data, err := s.getModelArticles(userId, list)
	if err != nil {
		return nil, err
	}
	if input.IsAdmin == 1 {
		m := make(map[string]interface{})
		m["list"] = data
		m["count"] = *count
		return m, nil
	}
	return data, nil
}

// GetUserEventList 获取用户事件列表
func (s *QuestionService) GetUserEventList(evenType string, userId int64, page, pageSize int) (interface{}, error) {
	result, err := s.questionRepo.Events(evenType, userId, page, pageSize)
	if err != nil {
		logger.Log.Error(fmt.Sprintf("GetUserEventList error: %v", err))
		return nil, fmt.Errorf("GetUserEventList error")
	}
	if result == nil {
		return nil, nil
	}
	var list []interface{}
	for _, v := range *result {
		target, _ := utils.StructToMap(v)
		target["banner"] = v.Banner
		target["text_content"] = v.Content
		list = append(list, target)
	}
	return list, nil
}

// GetTopicList 获取话题文章
func (s *QuestionService) GetTopicList(userId int64, input *dto.QuestionGetTopicListRequest) (interface{}, error) {
	orderStr := "created_at ASC"
	if input.Type == "latest" {
		orderStr = "created_at DESC"
	}
	result, err := s.questionRepo.GetTopicArticleList(input.TageId, orderStr, input.Page, input.PageSize)
	if err != nil {
		logger.Log.Error(fmt.Sprintf("get topic list: %s", err.Error()))
		return nil, fmt.Errorf("topic query failed")
	}
	return s.getModelArticles(userId, result)
}

// ReviewArticle 审核文章
func (s *QuestionService) ReviewArticle(questionId int64, status int) error {
	err := s.questionRepo.ReviewArticle(questionId, status)
	if err != nil {
		logger.Log.Error(fmt.Sprintf("review question: %s", err.Error()))
		return fmt.Errorf("article review failed")
	}
	return nil
}

// GetAdminList 获取文章列表
func (s *QuestionService) GetAdminList(input *dto.QuestionAdminGetListRequest) (interface{}, error) {
	m := make(map[string]interface{})

	var status, hidden int
	if input.Status == "pending" {
		// 待审核
		status = 0
		hidden = 0
	} else if input.Status == "approved" {
		// 审核通过
		status = 1
		hidden = 0
	} else {
		// 隐藏
		status = -1
		hidden = 1
	}

	result, count, err := s.questionRepo.AdminGetList(input.Search, status, hidden, input.TimeSort, input.ReportCount, input.Page, input.PageSize)
	if err != nil {
		logger.Log.Error(fmt.Sprintf("get admin question list: %s", err.Error()))
		return nil, fmt.Errorf("get admin question list failed")
	}
	if *count == 0 {
		m["list"] = []interface{}{}
		m["count"] = 0
		return m, nil
	}
	// 先便利一遍
	var userIdList []int64
	for _, v := range result {
		userIdList = append(userIdList, v.AuthorId)
		userIdList = append(userIdList, v.AuditorId)
	}
	users, err := s.userRepo.GetUserByIdList(userIdList)
	userMap := make(map[int64]*repository.UgcUser)
	for _, v := range users {
		userMap[v.UserId] = v
	}
	if err != nil {
		logger.Log.Error(fmt.Sprintf("get user: %s", err.Error()))
		return nil, fmt.Errorf("get user failed")
	}

	var data []interface{}
	for _, v := range result {
		item, _ := utils.StructToMap(v)
		item["created_at"] = time.Unix(v.CreatedAt, 0).Format("2006-01-02 15:04:05")
		item["author"] = userMap[v.AuthorId]
		if v.AuditorId > 0 {
			item["auditor"] = userMap[v.AuditorId]
		}
		data = append(data, item)
	}

	m["list"] = data
	m["count"] = count
	return m, nil
}

// EditAdminStatus 修改管理状态
func (s *QuestionService) EditAdminStatus(userId, questionId int64, business string) error {
	var str string
	var noticeComment string
	if business == "pass" {
		str = "status=1"
		noticeComment = "The article has been reviewed."
	}
	if business == "reject" {
		str = "status=2"
		noticeComment = "The article has been rejected."
	}
	if business == "hidden" {
		str = "hidden = CASE WHEN hidden = 1 THEN 0 ELSE 1 END"
		noticeComment = "The article has been hidden."
	}
	if business == "recommend" {
		str = "recommend = CASE WHEN recommend = 1 THEN 0 ELSE 1 END"
	}
	if business == "recommend_cat" {
		str = "recommend_cat = CASE WHEN recommend_cat = 1 THEN 0 ELSE 1 END"
	}
	str += fmt.Sprintf(" ,auditor_id=%d ", userId)
	err := s.questionRepo.EditAdminStatus(questionId, str)
	if err != nil {
		logger.Log.Error(fmt.Sprintf("edit admin status: %s", err.Error()))
		return fmt.Errorf("edit admin status failed")
	}
	go func() {
		// 添加操作日志
		action := "edit"
		desc := fmt.Sprintf("edit Status[%s]", business)
		s.operLoggerRepo.Add(userId, questionId, "ugc_questions", &action, &desc)
		if noticeComment != "" {
			question, _ := s.questionRepo.Get(questionId, false)
			noticesService := NewNoticesService()
			m := make(map[string]interface{})
			m["message"] = noticeComment
			if err := noticesService.Add(userId, "system", question.AuthorId, "system", utils.ToJson(m)); err != nil {
				logger.Log.Error(err.Error())
			}
		}
	}()
	return nil
}

// EditAdminAuditor 修改管理审核人
func (s *QuestionService) EditAdminAuditor(userId, questionId int64, auditorId int64) error {
	err := s.questionRepo.EditAdminAuditor(questionId, auditorId)
	if err != nil {
		logger.Log.Error(fmt.Sprintf("edit admin auditor: %s", err.Error()))
		return fmt.Errorf("edit admin auditor failed")
	}
	go func() {
		user, _ := s.userRepo.GetUserById(userId)
		// 添加操作日志
		action := "edit"
		desc := fmt.Sprintf("edit admin auditor[%s]", user.Username)
		s.operLoggerRepo.Add(userId, questionId, "ugc_questions", &action, &desc)
	}()
	return nil
}
