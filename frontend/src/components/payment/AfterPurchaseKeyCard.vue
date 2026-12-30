<template>
  <div
    v-if="advice"
    class="w-full rounded-xl border p-4 text-left"
    :class="advice.kind === 'reuse' ? 'border-emerald-200 bg-emerald-50 dark:border-emerald-900/50 dark:bg-emerald-900/15' : 'border-amber-200 bg-amber-50 dark:border-amber-900/50 dark:bg-amber-900/15'"
    :data-kind="advice.kind"
    data-testid="after-purchase-key"
  >
    <template v-if="advice.kind === 'reuse'">
      <p class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('payment.result.nextStep.reuseTitle') }}</p>
      <p class="mt-1 text-sm leading-6 text-gray-600 dark:text-dark-300">
        {{ t(orderType === 'subscription' ? 'payment.result.nextStep.reuseSubscription' : 'payment.result.nextStep.reuseBalance') }}
      </p>
      <router-link to="/dashboard?setup=1" class="mt-2 inline-block text-sm text-primary-600 hover:underline dark:text-primary-400" data-testid="after-purchase-setup">
        {{ t('payment.result.nextStep.notWorking') }}
      </router-link>
    </template>
    <template v-else>
      <p class="text-sm font-semibold text-gray-900 dark:text-white">{{ t('payment.result.nextStep.setupTitle') }}</p>
      <p class="mt-1 text-sm leading-6 text-gray-600 dark:text-dark-300">
        {{ advice.platform ? t('payment.result.nextStep.setupPlatform', { platform: advice.platform }) : t('payment.result.nextStep.setupNoKey') }}
      </p>
      <router-link :to="advice.platform ? '/keys?action=create' : '/dashboard?setup=1'" class="btn btn-primary btn-sm mt-3" data-testid="after-purchase-setup">
        {{ t(advice.platform ? 'payment.result.nextStep.createKey' : 'payment.result.nextStep.setupAction') }}
      </router-link>
    </template>
  </div>
</template>

<script setup lang="ts">
// Right after paying, answer 「我要不要重新配置？」. With smart billing the key someone already uses
// draws on what they just bought, but nothing said so: people re-did a working setup and broke it.
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { keysAPI } from '@/api/keys'
import { growthAPI } from '@/api/growth'
import { paymentAPI } from '@/api/payment'
import { afterPurchaseAdvice, type AfterPurchaseAdvice } from '@/utils/afterPurchase'

const props = defineProps<{ orderType: string; planId?: number }>()
const { t } = useI18n()
const advice = ref<AfterPurchaseAdvice | null>(null)

onMounted(async () => {
  try {
    const [keys, config, plans] = await Promise.all([
      keysAPI.list(1, 100, { status: 'active' }),
      growthAPI.getPublicConfig(),
      props.orderType === 'subscription' ? paymentAPI.getPlans().then((r) => r.data) : Promise.resolve([])
    ])
    advice.value = afterPurchaseAdvice({
      orderType: props.orderType,
      plan: plans.find((p) => p.id === props.planId),
      keys: keys.items || [],
      smartBilling: !!config.smart_billing
    })
  } catch {
    // Better no advice than wrong advice.
  }
})
</script>
