/**
 *
 *  User: xuqing
 *  Date: 13:59
 *  Email: 544730126@qq.com
 *  Blog: https://blog.fenglide.com.cn/
 *  Project: web
 *  Action: 文件操作
 *
 */

import apiClient from "@/api/index.js";
import {md5} from "js-md5"

const uploadFile = async (formData) => {
    return await apiClient.post("/file/upload.json", formData, {
        headers: {
            'Content-Type': 'multipart/form-data',
        },
    })
}

export const fileAPI = {
    async upload(file) {
        const fileName = file.name
        const fileMD5 = md5(Date.now() + file.name + Date.now())
        //判断文件是否需要切片，大于1M就得切
        const isChunk = file.size > 1024 * 1024
        //需要切片
        if (isChunk) {
            //分片大小 1M
            const chunkSize = 1024 * 1024
            const chunkCount = Math.ceil(file.size / chunkSize)
            let start = 0
            let end = chunkSize
            //切片数量
            //开始切片
            for (let i = 0; i < chunkCount; i++) {
                let chunk = file.slice(start, end)
                const formData = new FormData()
                try {
                    formData.append("is_chunk", 1)
                    formData.append("file_name", fileName)
                    formData.append("file", chunk)
                    formData.append("file_md5", fileMD5)
                    formData.append("chunk_number", i + 1)
                    formData.append("total_size", chunkCount)
                    const {data} = await uploadFile(formData)
                    if (data) {
                        return data
                    }

                } finally {
                    start += chunkSize
                    end += chunkSize
                }
            }
        } else {
            // 不需要切片
            const formData = new FormData()
            formData.append("is_chunk", 0)
            formData.append("file_name", fileName)
            formData.append("file", file)
            formData.append("file_md5", fileMD5)
            const {data} = await uploadFile(formData)
            return data
        }
    },
    getURL(fileId, fileHash = undefined) {
        let params = {}
        if (fileId) params.file_id = fileId
        if (fileHash) params.file_hash = fileHash
        //转get参数
        return `${import.meta.env.VITE_APP_BASE_API_KEY}/file/get.json?${Object.keys(params).map(key => `${key}=${params[key]}`).join("&")}`
    },
}