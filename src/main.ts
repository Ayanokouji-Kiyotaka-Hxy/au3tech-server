import { createApp } from 'vue';

import App from '@/App.vue';
import router from '@/router';
import { pinia, useAppStore } from '@/stores/index.js';
import ElementPlus from 'element-plus';
import zhCn from 'element-plus/es/locale/lang/zh-cn';
import * as ElementPlusIconsVue from '@element-plus/icons-vue';

import '@/styles/index.less';
import 'element-plus/dist/index.css';
import { setupDirectives } from '@/directives';

const app = createApp(App);

// 全量注册 Element Plus 图标，菜单/按钮可用字符串名引用
for (const [key, component] of Object.entries(ElementPlusIconsVue)) {
  app.component(key, component);
}

app.use(pinia);
app.use(router);
app.use(ElementPlus, { locale: zhCn });

setupDirectives(app);

useAppStore(pinia).initTheme();

app.mount('#app');
