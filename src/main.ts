import { createApp } from 'vue';

import App from '@/App.vue';
import router from '@/router';
import { pinia } from '@/stores/index.js';
import ElementPlus from 'element-plus';
import zhCn from 'element-plus/es/locale/lang/zh-cn';
import * as ElementPlusIconsVue from '@element-plus/icons-vue';

import '@/styles/reset.less';
import 'element-plus/dist/index.css';

const app = createApp(App);

// 全量注册 Element Plus 图标，菜单/按钮可用字符串名引用
for (const [key, component] of Object.entries(ElementPlusIconsVue)) {
  app.component(key, component);
}

app.use(pinia);
app.use(router);
app.use(ElementPlus, { locale: zhCn });

app.mount('#app');
