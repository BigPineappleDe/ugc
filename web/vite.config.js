import {defineConfig, loadEnv} from 'vite'
import vue from '@vitejs/plugin-vue'
import {resolve} from "path";
import AutoImport from "unplugin-auto-import/vite"
import Components from "unplugin-vue-components/vite"
import {NaiveUiResolver} from "unplugin-vue-components/resolvers"
import svgLoader from 'vite-svg-loader'

// https://vite.dev/config/
export default defineConfig(({mode}) => {
    const env = loadEnv(mode, process.cwd())

    let fileName = "dist"
    if (env.VITE_APP_PROJECT_ROLE === "admin") fileName = `admin_${fileName}`

    return {
        plugins: [
            vue(),
            AutoImport({
                imports: [
                    'vue',
                    {
                        'naive-ui': [
                            'useDialog',
                            'useMessage',
                            'useNotification',
                            'useLoadingBar'
                        ]
                    }
                ]
            }),
            Components({
                resolvers: [NaiveUiResolver()]
            }),
            svgLoader(),
        ],
        server: {
            host: env.VITE_APP_HOST,
            port: env.VITE_APP_PROT,
            proxy: {
                [env.VITE_APP_BASE_API_KEY]: {
                    target: env.VITE_APP_BASE_API,
                    changeOrigin: true,
                    rewrite: path => path.replace(new RegExp('^' + env.VITE_APP_BASE_API_KEY), "")
                }
            }
        },
        resolve: {
            //别名配置
            alias: {
                "@": resolve(__dirname, "src"), //配置src的别名
            }
        },
        //打包路径
        build: {
            outDir: fileName,
            assetsPublicPath: "./"
        },
        assetsInclude: ['**/*.docx'],
    }
})
