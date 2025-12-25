/**
 *
 *  User: xuqing
 *  Date: 21:37
 *  Email: 544730126@qq.com
 *  Blog: https://blog.fenglide.com.cn/
 *  Project: web
 *  Action: 分类业务
 *
 */
import apiClient from "@/api/index.js";

export const categoryAdminAPI = {
    add(data) {
        return apiClient.post("/category/add.json", data)
    },
    edit(data) {
        return apiClient.post("/category/edit.json", data)
    },
    get() {
        return apiClient.post("/category/get.json")
    },
    del(category_id){
        return  apiClient.post("/category/del.json", {category_id})
    }
}

export const categoryAPI = {
    get(params = {}) {
        return apiClient.post("/category/get.json", params)
    }
}