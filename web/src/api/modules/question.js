/**
 *
 *  User: xuqing
 *  Date: 23:03
 *  Email: 544730126@qq.com
 *  Blog: https://blog.fenglide.com.cn/
 *  Project: web
 *  Action: 文章业务
 *
 */

import apiClient from "@/api/index.js";


export const questionAPI = {
    add(params = {}) {
        return apiClient.post("/question/add.json", params)
    },
    get(params) {
        return apiClient.post("/question/get.json", params)
    },
    list(params) {
        return apiClient.post("/question/list.json", params)
    },
    like(params) {
        return apiClient.post("/question/like.json", params)
    },
    collection(params) {
        return apiClient.post("/question/collection.json", params)
    },
    getUserEvents(type, user_id, page, page_size) {
        return apiClient.post("/question/events.json", {type, user_id, page, page_size})
    },
    getTopicList(params) {
        return apiClient.post("/question/topic.json", params)
    }
}

export const questionAdminAPI = {
    reviewArticle(params = {}) {
        return apiClient.post("/question/review.json", params)
    },
    get(params = {}) {
        return apiClient.post("/question/admin/get.json", params)
    },
    editStatus(question_id, type) {
        return apiClient.post("/question/admin/editStatus.json", {question_id, type})
    },
    editAuditor(question_id, auditor_id){
        return apiClient.post("/question/admin/editAuditor.json", {question_id, auditor_id})
    }

}