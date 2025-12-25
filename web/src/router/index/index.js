/**
 *
 *  User: xuqing
 *  Date: 00:37
 *  Email: 544730126@qq.com
 *  Blog: https://blog.fenglide.com.cn/
 *  Project: web
 *  Action:
 *
 */

export default [
    {
        path: '/login',
        name: 'Login',
        component: () => import('@/views/login/Index.vue'),
        redirect: '/login/main',
        children: [
            {
                path: '/login/main',
                name: 'LoginMain',
                component: () => import('@/views/login/Main.vue')
            },
            {
                path: '/login/join',
                name: 'LoginJoin',
                component: () => import('@/views/login/Join.vue')
            },
            /*{
                path: '/register',
                name: 'Register',
                component: () => import('@/views/register/Index.vue')
            },*/
            {
                path: '/login/form/:type',
                name: 'LoginForm',
                component: () => import('@/views/register/Index.vue')
            },
            {
                path: '/login/email',
                name: 'LoginEmail',
                component: () => import('@/views/login/components/Email.vue')
            },
            {
                path: '/bindCategory',
                name: 'BindCategory',
                component: () => import('@/views/login/BindCategory.vue')
            },
        ]
    },
    {
        path: '/',
        name: 'Index',
        component: () => import('@/views/client/Index.vue'),
        redirect: '/home',
        children: [
            {
                path: '/info/:userid',
                name: 'UserInfo',
                meta: {
                    headback: false,
                },
                component: () => import('@/views/client/user/info/Index.vue')
            },
            {
                path: '/home',
                name: 'Home',
                meta: {
                    headback: false,
                },
                component: () => import('@/views/client/home/Index.vue')
            },
            {
                path: '/search',
                name: 'Search',
                meta: {
                    headback: false,
                },
                component: () => import('@/views/client/home/Index.vue')
            },
            {
                path: '/category/:name',
                name: 'Category',
                meta: {
                    headback: false,
                },
                component: () => import('@/views/client/home/Index.vue')
            },
            {
                path: '/topic/:id/:qid?/:qt?',
                name: 'Topic',
                meta: {
                    headback: false,
                },
                component: () => import('@/views/client/topic/Index.vue')
            },
            {
                path: '/detail/:id/:title?',
                name: 'Detail',
                meta: {
                    headback: false,
                },
                component: () => import('@/views/client/content/detail/Index.vue')
            },
            {
                path: '/notice',
                name: 'Notice',
                meta: {
                    headback: false,
                },
                component: () => import('@/views/client/notice/Index.vue'),
            },
            {
                path: '/privacypolicy',
                name: 'PrivacyPolicy',
                meta: {
                    headback: false,
                },
                component: () => import('@/views/client/statement/PrivacyPolicy.vue'),
            },
            {
                path: '/termsofservice',
                name: 'TermsOfService',
                meta: {
                    headback: false,
                },
                component: () => import('@/views/client/statement/TermsOfService.vue'),
            },
            {
                path: '/cookienotice',
                name: 'CookieNotice',
                meta: {
                    headback: false,
                },
                component: () => import('@/views/client/statement/CookieNotice.vue'),
            },
            {
                path: '/setting',
                name: 'Setting',
                meta: {
                    headback: false,
                    menuShow: false,
                },
                component: () => import('@/views/client/setting/Index.vue'),
            },
        ],
    },
    {
        path: '/detail/edit/:catId?',
        name: 'DetailEdit',
        meta: {
            headback: false,
            requireLogin: true,
        },
        component: () => import('@/views/client/content/edit/Index.vue')
    },
]