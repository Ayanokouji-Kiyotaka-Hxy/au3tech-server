import type { RouteRecordRaw } from 'vue-router';

const Layout = () => import('@/layout/index.vue');

// * 需要登录的路由
export const asyncRoutes: RouteRecordRaw[] = [
  {
    path: '/',
    component: Layout,
    redirect: '/dashboard',
    meta: {
      title: '首页',
      icon: 'HomeFilled',
    },
    children: [
      {
        path: 'dashboard',
        name: 'Dashboard',
        component: () => import('@/views/dashboard/index.vue'),
        meta: {
          title: '工作台',
          icon: 'HomeFilled',
        },
      },
      {
        path: 'assets',
        name: 'AssetGroup',
        redirect: '/assets/list',
        meta: { title: '素材管理', icon: 'Picture' },
        children: [
          {
            path: 'list',
            name: 'Assets',
            component: () => import('@/views/assets/list/index.vue'),
            meta: { title: '素材列表', icon: 'List' },
          },
          {
            path: 'tags',
            name: 'AssetTags',
            component: () => import('@/views/assets/tags/index.vue'),
            meta: { title: '素材标签', icon: 'Star' },
          },
          {
            path: 'list/:id/i18n',
            name: 'AssetI18n',
            component: () => import('@/views/assets/list/i18n.vue'),
            meta: { title: '素材国际化', hidden: true },
          },
          {
            path: 'tags/:id/i18n',
            name: 'AssetTagI18n',
            component: () => import('@/views/assets/tags/i18n.vue'),
            meta: { title: '标签国际化', hidden: true },
          },
        ],
      },
      {
        path: 'materials',
        name: 'MaterialGroup',
        redirect: '/materials/list',
        meta: { title: '材料管理', icon: 'Box' },
        children: [
          {
            path: 'list',
            name: 'Materials',
            component: () => import('@/views/materials/list/index.vue'),
            meta: { title: '材料列表', icon: 'List' },
          },
          {
            path: 'categories',
            name: 'MaterialCategories',
            component: () => import('@/views/materials/categories/index.vue'),
            meta: { title: '材料分类', icon: 'FolderOpened' },
          },
          {
            path: 'features',
            name: 'MaterialFeatures',
            component: () => import('@/views/materials/features/index.vue'),
            meta: { title: '材料特性', icon: 'CollectionTag' },
            children: [],
          },
          {
            path: 'list/:id/i18n',
            name: 'MaterialI18n',
            component: () => import('@/views/materials/list/i18n.vue'),
            meta: { title: '材料国际化', hidden: true },
          },
          {
            path: 'categories/:id/i18n',
            name: 'MaterialCategoryI18n',
            component: () => import('@/views/materials/categories/i18n.vue'),
            meta: { title: '分类国际化', hidden: true },
          },
          {
            path: 'features/:id/i18n',
            name: 'MaterialFeatureI18n',
            component: () => import('@/views/materials/features/i18n.vue'),
            meta: { title: '特性国际化', hidden: true },
          },
          {
            path: 'detail/:id',
            name: 'MaterialDetail',
            component: () => import('@/views/materials/detail/index.vue'),
            meta: { title: '材料详情', hidden: true },
          },
        ],
      },
      {
        path: 'configs',
        name: 'Configs',
        component: () => import('@/views/configs/index.vue'),
        meta: { title: '机器配置', icon: 'Setting' },
      },
      {
        path: 'users',
        name: 'Users',
        component: () => import('@/views/users/index.vue'),
        meta: { title: '用户管理', icon: 'User' },
      },
      {
        path: 'profile',
        name: 'Profile',
        component: () => import('@/views/profile/index.vue'),
        meta: { title: '个人中心', icon: 'User', hidden: true },
      },
    ],
  },
];

// * 无需layout的路由
export const constantRoutes: RouteRecordRaw[] = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/login/index.vue'),
    meta: { title: '登录', public: true, hidden: true },
  },
  {
    path: '/404',
    name: 'NotFound',
    component: () => import('@/views/error/404.vue'),
    meta: { title: '页面不存在', public: true, hidden: true },
  },
  {
    path: '/403',
    name: 'Forbidden',
    component: () => import('@/views/error/403.vue'),
    meta: { title: '无权限', public: true, hidden: true },
  },
];
