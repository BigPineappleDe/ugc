/**
 *
 *  User: xuqing
 *  Date: 00:37
 *  Email: 544730126@qq.com
 *  Blog: https://blog.fenglide.com.cn/
 *  Project: web
 *  Action: 管理系统路由
 *
 */

export default [
    {
        path: '/login',
        name: 'Login',
        component: () => import('@/views/login/Admin.vue'),
    },
    /*{
        path: '/admin/audit',
        name: 'AdminAudit',
        meta: {title: 'Audit'},
        children: [
            {
                path: '/admin/audit/list',
                name: 'AdminAuditList',
                component: () => import('@/views/admin/audit/Index.vue'),
                meta: {title: 'Audit List'}
            },
            {
                path: '/admin/audit/log',
                name: 'AdminAuditLog',
                component: () => import('@/views/admin/audit/Log.vue'),
                meta: {title: 'Audit Log'}
            },
        ]
    },*/
    /*{
        path: '/admin/review',
        name: 'AdminReview',
        meta: {title: 'Review'},
        children: [
            {
                path: '/admin/review/article',
                name: 'AdminReviewArticle',
                component: () => import('@/views/admin/review/article/Index.vue'),
                meta: {title: 'Article'}
            },
            {
                path: '/admin/review/comment',
                name: 'AdminReviewComment',
                component: () => import('@/views/admin/review/comment/Index.vue'),
                meta: {title: 'Comment'}
            },
            {
                path: '/admin/review/user',
                name: 'AdminReviewUser',
                component: () => import('@/views/admin/review/user/Index.vue'),
                meta: {title: 'User'}
            }
        ]
    },
    {
        path: '/admin/feedback',
        name: 'AdminFeedback',
        component: () => import('@/views/admin/feedback/Index.vue'),
        meta: {title: 'Feedback'},
    },*/
]