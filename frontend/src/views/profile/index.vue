<script setup lang="ts">
import { authApi } from '@/api';
import { useAuthStore } from '@/stores';
import { ElMessage, ElMessageBox, type FormRules } from 'element-plus';
import { computed, ref, useTemplateRef } from 'vue';
import { useRouter } from 'vue-router';

const router = useRouter();
const authStore = useAuthStore();

// ! ----- 基本信息 -----
const user = computed(() => authStore.user);
const avatarText = computed(() => {
  const name = authStore.displayName || '';
  return name.charAt(0).toUpperCase() || 'U';
});

// ! ----- 修改密码 -----
const formRef = useTemplateRef('formRef');
const form = ref({
  oldPassword: '',
  newPassword: '',
  confirmPassword: '',
});

const rules: FormRules = {
  oldPassword: [{ required: true, message: '请输入当前密码', trigger: 'blur' }],
  newPassword: [
    { required: true, message: '请输入新密码', trigger: 'blur' },
    { min: 6, message: '新密码至少 6 个字符', trigger: 'blur' },
    { max: 64, message: '不超过 64 个字符', trigger: 'blur' },
  ],
  confirmPassword: [
    { required: true, message: '请再次输入新密码', trigger: 'blur' },
    {
      validator: (_rule, value: string, callback) => {
        if (value !== form.value.newPassword) callback(new Error('两次输入不一致'));
        else callback();
      },
      trigger: 'blur',
    },
  ],
};

const submitting = ref(false);
const onChangePassword = async () => {
  const valid = await formRef.value?.validate().catch(() => false);
  if (!valid) return;

  if (form.value.oldPassword === form.value.newPassword) {
    ElMessage.warning('新密码不能与当前密码相同');
    return;
  }

  submitting.value = true;
  try {
    await authApi.changePassword({
      oldPassword: form.value.oldPassword,
      newPassword: form.value.newPassword,
    });
    ElMessage.success('密码修改成功');

    // 旧 JWT 仍有效，主动登出并要求用新密码重新登录
    await ElMessageBox.alert('为保证账户安全，请使用新密码重新登录。', '密码已修改', {
      confirmButtonText: '去登录',
    }).catch(() => {});

    authStore.logout();
    router.replace('/login');
  } catch {
    // 错误提示由 request.ts 统一处理（如旧密码错误会展示后端 {error}）
  } finally {
    submitting.value = false;
  }
};

const resetForm = () => {
  form.value.oldPassword = '';
  form.value.newPassword = '';
  form.value.confirmPassword = '';
  formRef.value?.clearValidate();
};
</script>

<template>
  <div class="profile-page">
    <el-row :gutter="16">
      <el-col :xs="24" :md="10">
        <el-card class="info-card">
          <template #header>
            <div class="card-header">
              <span>基本信息</span>
            </div>
          </template>

          <div class="avatar-block">
            <el-avatar :size="72" class="avatar">{{ avatarText }}</el-avatar>
            <div class="avatar-name">{{ authStore.displayName }}</div>
            <el-tag :type="authStore.isAdmin ? 'danger' : 'info'" effect="plain" size="small">
              {{ user?.role ?? '-' }}
            </el-tag>
          </div>

          <el-descriptions :column="1" border size="small" class="info-desc">
            <el-descriptions-item label="用户 ID">
              {{ user?.id ?? '-' }}
            </el-descriptions-item>
            <el-descriptions-item label="姓名">
              {{ user?.name || '-' }}
            </el-descriptions-item>
            <el-descriptions-item label="邮箱">
              {{ user?.email || '-' }}
            </el-descriptions-item>
            <el-descriptions-item label="角色">
              <el-tag :type="authStore.isAdmin ? 'danger' : 'info'" size="small">
                {{ user?.role ?? '-' }}
              </el-tag>
            </el-descriptions-item>
          </el-descriptions>
        </el-card>
      </el-col>

      <!-- 修改密码 -->
      <el-col :xs="24" :md="14">
        <el-card class="pwd-card">
          <template #header>
            <div class="card-header">
              <span>修改密码</span>
            </div>
          </template>

          <el-form
            ref="formRef"
            :model="form"
            :rules="rules"
            label-width="100px"
            class="pwd-form"
            @submit.prevent="onChangePassword"
          >
            <el-form-item label="当前密码" prop="oldPassword">
              <el-input
                v-model="form.oldPassword"
                type="password"
                show-password
                placeholder="请输入当前密码"
                autocomplete="current-password"
                maxlength="64"
              />
            </el-form-item>
            <el-form-item label="新密码" prop="newPassword">
              <el-input
                v-model="form.newPassword"
                type="password"
                show-password
                placeholder="至少 6 个字符"
                autocomplete="new-password"
                maxlength="64"
              />
            </el-form-item>
            <el-form-item label="确认密码" prop="confirmPassword">
              <el-input
                v-model="form.confirmPassword"
                type="password"
                show-password
                placeholder="再次输入新密码"
                autocomplete="new-password"
                maxlength="64"
                @keyup.enter="onChangePassword"
              />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" :loading="submitting" native-type="submit">
                确认修改
              </el-button>
              <el-button :disabled="submitting" @click="resetForm">重置</el-button>
            </el-form-item>
          </el-form>

          <el-alert
            title="修改成功后需要重新登录"
            type="info"
            :closable="false"
            show-icon
            class="pwd-tip"
          />
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<style lang="less" scoped>
.profile-page {
  .card-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    font-weight: 500;
  }

  .avatar-block {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: @spacing-sm;
    padding: @spacing-md 0 @spacing-lg;

    .avatar {
      background: var(--color-primary);
      color: #fff;
      font-size: 28px;
      font-weight: 600;
    }

    .avatar-name {
      font-size: @font-size-lg;
      color: var(--color-text-primary);
      font-weight: 500;
    }
  }

  .info-desc {
    :deep(.el-descriptions__label) {
      width: 100px;
    }
  }

  .pwd-form {
    max-width: 460px;
  }

  .pwd-tip {
    margin-top: @spacing-md;
  }

  .el-row {
    row-gap: @spacing-md; // 解决 xs 换行后上下贴边 / 边框"重叠"

    // 并排时让卡片等高
    .el-col {
      display: flex;

      :deep(.el-card) {
        flex: 1; // 或 height: 100%
        display: flex;
        flex-direction: column;

        :deep(.el-card__body) {
          flex: 1;
        }
      }
    }
  }
}
</style>
