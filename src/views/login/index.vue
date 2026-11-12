<template>
  <div class="login-page">
    <div class="login-card">
      <div class="brand">
        <h1>goserver Admin</h1>
        <p>后台管理系统</p>
      </div>

      <el-form
        ref="formRef"
        :model="form"
        :rules="rules"
        size="large"
        label-position="top"
        @submit.prevent="onSubmit"
      >
        <el-form-item label="邮箱" prop="email">
          <el-input
            v-model="form.email"
            placeholder="请输入邮箱"
            prefix-icon="Message"
            autocomplete="username"
            clearable
          />
        </el-form-item>
        <el-form-item label="密码" prop="password">
          <el-input
            v-model="form.password"
            type="password"
            placeholder="请输入密码"
            prefix-icon="Lock"
            autocomplete="current-password"
            show-password
          />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" class="submit-btn" :loading="loading" native-type="submit">
            登 录
          </el-button>
        </el-form-item>
      </el-form>

      <el-alert title="仅限管理员账号登录" type="info" :closable="false" show-icon class="tip" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { ElMessage, type FormInstance, type FormRules } from 'element-plus';
import { useAuthStore } from '@/stores/auth';
import type { LoginParams } from '@/types';

const router = useRouter();
const route = useRoute();
const authStore = useAuthStore();

const formRef = ref<FormInstance>();
const loading = ref(false);

const form = reactive<LoginParams>({
  email: '',
  password: '',
});

const rules: FormRules<LoginParams> = {
  email: [
    { required: true, message: '请输入邮箱', trigger: 'blur' },
    { type: 'email', message: '邮箱格式不正确', trigger: ['blur', 'change'] },
  ],
  password: [
    { required: true, message: '请输入密码', trigger: 'blur' },
    { min: 6, message: '密码至少 6 位', trigger: 'blur' },
  ],
};

async function onSubmit() {
  if (loading.value) return;

  const valid = await formRef.value?.validate().catch(() => false);
  if (!valid) return;

  loading.value = true;
  try {
    await authStore.login({ email: form.email, password: form.password });
    ElMessage.success('登录成功');
    const redirect = (route.query.redirect as string) || '/dashboard';
    console.log(redirect);

    // 防重定向到登录页自身
    router.replace(redirect.startsWith('/login') ? '/dashboard' : redirect);
  } finally {
    loading.value = false;
  }
}
</script>

<style scoped lang="less">
.login-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #1f2937 0%, #374151 50%, #4b5563 100%);

  .login-card {
    width: 400px;
    padding: 40px 36px 28px;
    background: #fff;
    border-radius: 12px;
    box-shadow: 0 20px 40px rgba(0, 0, 0, 0.25);

    .brand {
      text-align: center;
      margin-bottom: 28px;

      & h1 {
        margin: 0;
        font-size: 22px;
        color: #1f2937;
      }

      & p {
        margin: 6px 0 0;
        font-size: 13px;
        color: #6b7280;
      }
    }

    .submit-btn {
      width: 100%;
    }

    .tip {
      margin-top: 8px;
    }
  }
}
</style>
