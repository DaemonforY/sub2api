<template>
  <div class="card" data-testid="quota-reset-settings">
    <div class="border-b border-gray-100 px-6 py-4 dark:border-dark-700">
      <h2 class="text-lg font-semibold text-gray-900 dark:text-white">{{ t('quotaReset.admin.title') }}</h2>
      <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">{{ t('quotaReset.admin.description') }}</p>
    </div>
    <div v-if="loading" class="flex justify-center p-6">
      <div class="h-6 w-6 animate-spin rounded-full border-2 border-primary-500 border-t-transparent"></div>
    </div>
    <div v-else class="space-y-5 p-6">
      <div class="flex items-center justify-between">
        <label class="font-medium text-gray-900 dark:text-white">{{ t('quotaReset.admin.enabled') }}</label>
        <Toggle v-model="form.enabled" data-testid="quota-reset-enabled" />
      </div>
      <div class="grid gap-4 sm:grid-cols-2">
        <div>
          <label class="input-label">{{ t('quotaReset.admin.pricePerUsd') }}</label>
          <input v-model.number="form.price_per_usd" type="number" min="0" step="0.01" class="input" data-testid="quota-reset-coef" />
          <p class="input-hint">{{ t('quotaReset.admin.pricePerUsdHint') }}</p>
          <p class="mt-1 text-xs text-primary-600 dark:text-primary-400">{{ t('quotaReset.admin.example', { price: examplePrice }) }}</p>
        </div>
        <div>
          <label class="input-label">{{ t('quotaReset.admin.maxPerDay') }}</label>
          <input v-model.number="form.max_per_day" type="number" min="1" step="1" class="input" data-testid="quota-reset-max" />
        </div>
      </div>
      <div>
        <label class="input-label">{{ t('quotaReset.admin.platforms') }}</label>
        <div class="mt-1 flex flex-wrap gap-4">
          <label v-for="p in PLATFORMS" :key="p" class="flex items-center gap-2 text-sm text-gray-700 dark:text-gray-300">
            <input type="checkbox" class="h-4 w-4" :checked="form.platforms.includes(p)" @change="togglePlatform(p)" />
            {{ platformLabel(p) }}
          </label>
        </div>
        <p class="input-hint">{{ t('quotaReset.admin.platformsHint') }}</p>
      </div>
      <div v-if="form.platforms.length" data-testid="quota-reset-rules">
        <label class="input-label">{{ t('quotaReset.admin.rulesTitle') }}</label>
        <p class="input-hint mb-2">{{ t('quotaReset.admin.rulesHint') }}</p>
        <div class="overflow-x-auto">
          <table class="w-full text-sm">
            <thead>
              <tr class="text-left text-xs text-gray-500 dark:text-gray-400">
                <th class="py-1 pr-3 font-medium">{{ t('quotaReset.admin.rulePlatform') }}</th>
                <th class="py-1 pr-3 font-medium">{{ t('quotaReset.admin.rulePrice') }}</th>
                <th class="py-1 pr-3 font-medium">{{ t('quotaReset.admin.ruleMax') }}</th>
                <th class="py-1 pr-3 font-medium">{{ t('quotaReset.admin.ruleUsage') }}</th>
                <th class="py-1 font-medium"></th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="p in rulePlatforms" :key="p" :data-testid="`quota-reset-rule-${p}`">
                <td class="py-1 pr-3 whitespace-nowrap text-gray-700 dark:text-gray-300">{{ platformLabel(p) }}</td>
                <td class="py-1 pr-3">
                  <input v-model.number="form.platform_rules[p].price_per_usd" type="number" min="0" step="0.01" class="input w-24" :data-testid="`quota-reset-rule-price-${p}`" />
                </td>
                <td class="py-1 pr-3">
                  <input v-model.number="form.platform_rules[p].max_per_day" type="number" min="0" step="1" class="input w-20" />
                </td>
                <td class="py-1 pr-3">
                  <input v-model.number="form.platform_rules[p].max_account_usage_percent" type="number" min="0" max="100" step="1" class="input w-20" placeholder="0" :data-testid="`quota-reset-rule-usage-${p}`" />
                </td>
                <td class="py-1 whitespace-nowrap text-xs text-primary-600 dark:text-primary-400" :data-testid="`quota-reset-rule-example-${p}`">
                  {{ t('quotaReset.admin.ruleExample', { limit: exampleLimit(p), price: formatYuan(exampleLimit(p) * effectivePrice(p)) }) }}
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <p class="input-hint">{{ t('quotaReset.admin.ruleUsageHint') }}</p>
      </div>
      <div class="flex items-center justify-between gap-4">
        <div>
          <label class="font-medium text-gray-900 dark:text-white">{{ t('quotaReset.admin.wechatNotice') }}</label>
          <p class="input-hint">{{ t('quotaReset.admin.wechatNoticeHint') }}</p>
        </div>
        <Toggle v-model="form.wechat_notice" data-testid="quota-reset-wechat" />
      </div>
      <div class="flex justify-end">
        <button type="button" class="btn btn-primary" :disabled="saving" data-testid="quota-reset-save" @click="save">
          {{ t('quotaReset.admin.save') }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import Toggle from '@/components/common/Toggle.vue'
import { adminPaymentAPI, type QuotaResetPlatformRule, type QuotaResetSettings } from '@/api/admin/payment'
import { useAppStore } from '@/stores'
import { platformLabel } from '@/utils/platformColors'
import { extractI18nErrorMessage } from '@/utils/apiError'

const PLATFORMS = ['openai', 'anthropic', 'gemini', 'antigravity', 'grok']

const { t } = useI18n()
const appStore = useAppStore()
const loading = ref(true)
const saving = ref(false)
type RuleForm = QuotaResetPlatformRule
const form = reactive<QuotaResetSettings & { platform_rules: Record<string, RuleForm> }>({
  enabled: false, price_per_usd: 0.5, max_per_day: 1, platforms: ['openai'], platform_rules: {}, wechat_notice: true,
})

function formatYuan(n: number): string {
  const v = Math.round(n * 100) / 100
  return Number.isInteger(v) ? String(v) : v.toFixed(2)
}

const examplePrice = computed(() => formatYuan(40 * (Number(form.price_per_usd) || 0)))

/** Example daily limit per platform: Claude 月卡 (group 9) is $50/day, Codex Pro $40. */
function exampleLimit(p: string): number {
  return p === 'anthropic' ? 50 : 40
}

/** Every checked platform gets a rule row (zeros = use the global values). */
function ensureRules() {
  for (const p of form.platforms) {
    if (!form.platform_rules[p]) form.platform_rules[p] = { price_per_usd: 0, max_per_day: 0, max_account_usage_percent: 0 }
  }
}

const rulePlatforms = computed(() => form.platforms.filter(p => form.platform_rules[p]))

watch(() => [...form.platforms], ensureRules, { immediate: true })

/** The rate a platform sells at: its own when set, else the global one. */
function effectivePrice(p: string): number {
  const own = Number(form.platform_rules[p]?.price_per_usd) || 0
  return own > 0 ? own : Number(form.price_per_usd) || 0
}

function cleanRules(): Record<string, RuleForm> {
  const out: Record<string, RuleForm> = {}
  for (const [p, r] of Object.entries(form.platform_rules)) {
    out[p] = {
      price_per_usd: Math.max(0, Number(r.price_per_usd) || 0),
      max_per_day: Math.max(0, Math.floor(Number(r.max_per_day) || 0)),
      max_account_usage_percent: Math.min(100, Math.max(0, Math.floor(Number(r.max_account_usage_percent) || 0))),
    }
  }
  return out
}

function applySettings(data: QuotaResetSettings) {
  Object.assign(form, { ...data, platforms: data.platforms ?? [], platform_rules: { ...(data.platform_rules ?? {}) } })
  ensureRules()
}

function togglePlatform(p: string) {
  form.platforms = form.platforms.includes(p) ? form.platforms.filter(x => x !== p) : [...form.platforms, p]
}

async function load() {
  loading.value = true
  try {
    const { data } = await adminPaymentAPI.getQuotaResetSettings()
    applySettings(data)
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('quotaReset.admin.loadFailed')))
  } finally {
    loading.value = false
  }
}

async function save() {
  saving.value = true
  try {
    const { data } = await adminPaymentAPI.updateQuotaResetSettings({
      enabled: form.enabled,
      price_per_usd: Number(form.price_per_usd) || 0,
      max_per_day: Math.max(1, Math.floor(Number(form.max_per_day) || 1)),
      platforms: [...form.platforms],
      platform_rules: cleanRules(),
      wechat_notice: form.wechat_notice,
    })
    if (data) applySettings(data)
    appStore.showSuccess(t('quotaReset.admin.saved'))
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('quotaReset.admin.saveFailed')))
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>
