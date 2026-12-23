<template>
  <AppLayout>
    <div class="mx-auto max-w-4xl space-y-6">
      <div v-if="loading" class="flex items-center justify-center py-20">
        <div class="h-8 w-8 animate-spin rounded-full border-4 border-primary-500 border-t-transparent"></div>
      </div>
      <template v-else>
        <!-- Not sure which to pick: the public comparison page -->
        <p v-if="paymentPhase === 'select' && !selectedPlan && !course && !membership && !goodsItem && !quotaResetQuote" class="text-right text-sm">
          <router-link to="/pricing" class="text-primary-600 hover:underline dark:text-primary-400" data-testid="payment-compare-link">{{ t('pricing.compareLink') }}</router-link>
        </p>
        <!-- Tab Switcher (hide during payment and subscription confirm) -->
        <div v-if="tabs.length > 1 && paymentPhase === 'select' && !selectedPlan && !course && !membership && !goodsItem && !quotaResetQuote" class="flex space-x-1 rounded-xl bg-gray-100 p-1 dark:bg-dark-800">
          <button v-for="tab in tabs" :key="tab.key"
            class="flex-1 rounded-lg px-4 py-2.5 text-sm font-medium transition-all"
            :class="activeTab === tab.key ? 'bg-white text-gray-900 shadow dark:bg-dark-700 dark:text-white' : 'text-gray-500 hover:text-gray-700 dark:text-gray-400 dark:hover:text-gray-300'"
            @click="activeTab = tab.key">{{ tab.label }}</button>
        </div>
        <!-- Payment in progress (shared by recharge and subscription) -->
        <template v-if="paymentPhase === 'paying'">
          <PaymentStatusPanel
            :order-id="paymentState.orderId"
            :amount="paymentState.amount"
            :pay-amount="paymentState.payAmount"
            :qr-code="paymentState.qrCode"
            :expires-at="paymentState.expiresAt"
            :payment-type="paymentState.paymentType"
            :pay-url="paymentState.payUrl"
            :order-type="paymentState.orderType"
            :currency="paymentState.currency || selectedCurrency"
            :out-trade-no="paymentState.outTradeNo"
            :mobile-alipay-deep-link="paymentState.alipayMobilePrecreateDeepLink"
            @done="onPaymentDone"
            @success="onPaymentSuccess"
            @settled="onPaymentSettled"
          />
        </template>
        <!-- Tab content (select phase) -->
        <template v-else>
          <!-- 创作会员 checkout (/purchase?tab=membership) -->
          <template v-if="membership">
            <div class="card p-5" data-testid="membership-checkout">
              <p class="text-xs font-medium text-gray-400 dark:text-gray-500">{{ t('canvasMembership.checkout.label') }}</p>
              <h3 class="mt-1 text-lg font-bold text-gray-900 dark:text-white">{{ t('canvasMembership.checkout.title') }}</h3>
              <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">{{ t('canvasMembership.checkout.lead') }}</p>
              <p v-if="membership.until" class="mt-2 text-sm text-emerald-600 dark:text-emerald-400" data-testid="membership-until">{{ t('canvasMembership.checkout.until', { date: formatDateOnly(membership.until) }) }}</p>
            </div>
            <div v-if="!membership.on_sale" class="card py-12 text-center text-gray-500 dark:text-gray-400" data-testid="membership-off">{{ t('canvasMembership.checkout.notOnSale') }}</div>
            <template v-else>
              <div class="grid gap-3 sm:grid-cols-2">
                <button
                  v-for="plan in membership.plans"
                  :key="plan.id"
                  type="button"
                  :class="['card p-5 text-left transition', membershipPlan?.id === plan.id ? 'ring-2 ring-primary-500' : 'hover:ring-1 hover:ring-gray-300 dark:hover:ring-dark-500']"
                  :data-testid="`membership-plan-${plan.id}`"
                  @click="membershipPlan = plan"
                >
                  <p class="font-semibold text-gray-900 dark:text-white">{{ plan.name }}</p>
                  <div class="mt-2 flex items-baseline gap-2">
                    <span class="text-2xl font-bold text-primary-600 dark:text-primary-400">{{ formatCny(plan.price) }}</span>
                    <span v-if="plan.original_price && plan.original_price > plan.price" class="text-sm text-gray-400 line-through">{{ formatCny(plan.original_price) }}</span>
                  </div>
                  <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">{{ t('canvasMembership.checkout.perDay', { days: plan.days, price: formatCny(plan.price / plan.days) }) }}</p>
                </button>
              </div>
              <div class="card p-5 text-sm text-gray-600 dark:text-gray-300">
                <p class="font-medium text-gray-900 dark:text-white">{{ t('canvasMembership.checkout.benefitsTitle') }}</p>
                <ul class="mt-2 list-disc space-y-1 pl-5">
                  <li>{{ t('canvasMembership.checkout.benefit1') }}</li>
                  <li>{{ t('canvasMembership.checkout.benefit2') }}</li>
                  <li>{{ t('canvasMembership.checkout.benefit3') }}</li>
                </ul>
              </div>
              <div v-if="enabledMethods.length === 0" class="card py-16 text-center">
                <p class="text-gray-500 dark:text-gray-400">{{ t('payment.notAvailable') }}</p>
              </div>
              <template v-else>
                <div class="card p-6">
                  <PaymentMethodSelector :methods="membershipMethodOptions" :selected="selectedMethod" @select="selectedMethod = $event" />
                </div>
                <div v-if="feeRate > 0 && membershipPlan" class="card p-6">
                  <div class="space-y-2 text-sm">
                    <div class="flex justify-between">
                      <span class="text-gray-500 dark:text-gray-400">{{ t('payment.amountLabel') }}</span>
                      <span class="text-gray-900 dark:text-white">{{ formatCny(membershipPlan.price) }}</span>
                    </div>
                    <div class="flex justify-between">
                      <span class="text-gray-500 dark:text-gray-400">{{ t('payment.fee') }} ({{ feeRate }}%)</span>
                      <span class="text-gray-900 dark:text-white">{{ formatCny(membershipFeeAmount) }}</span>
                    </div>
                    <div class="flex justify-between border-t border-gray-200 pt-2 dark:border-dark-600">
                      <span class="font-medium text-gray-700 dark:text-gray-300">{{ t('payment.actualPay') }}</span>
                      <span class="text-lg font-bold text-primary-600 dark:text-primary-400">{{ formatCny(membershipTotalAmount) }}</span>
                    </div>
                  </div>
                </div>
                <label class="flex items-start gap-2 text-sm text-gray-600 dark:text-gray-300">
                  <input v-model="membershipAgree" type="checkbox" class="mt-0.5 h-4 w-4 shrink-0" data-testid="membership-agree" />
                  <span>{{ t('canvasMembership.checkout.agree') }}</span>
                </label>
                <button :class="['btn w-full py-3 text-base font-medium', paymentButtonClass]" :disabled="!canSubmitMembership || submitting" data-testid="membership-pay" @click="confirmMembership">
                  <span v-if="submitting" class="flex items-center justify-center gap-2">
                    <span class="h-4 w-4 animate-spin rounded-full border-2 border-white border-t-transparent"></span>
                    {{ t('common.processing') }}
                  </span>
                  <span v-else>{{ t('payment.createOrder') }} {{ formatCny(membershipTotalAmount) }}</span>
                </button>
              </template>
            </template>
            <button class="btn btn-secondary w-full" @click="leaveMembership">{{ t('common.cancel') }}</button>
          </template>
          <!-- Course checkout (/purchase?course=<slug>) -->
          <template v-else-if="course">
            <div class="card flex gap-4 p-5" data-testid="course-checkout">
              <img v-if="course.cover_url" :src="course.cover_url" alt="" class="h-20 w-32 shrink-0 rounded-lg object-cover" />
              <div class="min-w-0 flex-1">
                <p class="text-xs font-medium text-gray-400 dark:text-gray-500">{{ t('courses.checkout.label') }}</p>
                <h3 class="mt-1 truncate text-lg font-bold text-gray-900 dark:text-white">{{ course.title }}</h3>
                <p v-if="course.subtitle" class="mt-0.5 truncate text-sm text-gray-500 dark:text-gray-400">{{ course.subtitle }}</p>
                <div class="mt-2 flex flex-wrap items-baseline gap-2">
                  <span v-if="strikePrice(course)" class="text-sm text-gray-400 line-through">{{ formatCny(strikePrice(course)) }}</span>
                  <span class="text-2xl font-bold text-primary-600 dark:text-primary-400" data-testid="course-checkout-price">{{ formatCny(course.current_price) }}</span>
                  <span v-if="course.sale_active" class="rounded bg-rose-50 px-1.5 py-0.5 text-xs text-rose-600 dark:bg-rose-900/30 dark:text-rose-300">{{ t('courses.saleBadge') }}</span>
                  <span v-if="course.edu_applied" class="rounded bg-emerald-50 px-1.5 py-0.5 text-xs text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300">🎓 {{ t('courses.eduPrice') }}</span>
                </div>
              </div>
            </div>
            <EduVerifyCard v-if="course.edu_percent" @verified="reloadCourse" />
            <div v-if="enabledMethods.length === 0" class="card py-16 text-center">
              <p class="text-gray-500 dark:text-gray-400">{{ t('payment.notAvailable') }}</p>
            </div>
            <template v-else>
              <div class="card p-6">
                <PaymentMethodSelector :methods="courseMethodOptions" :selected="selectedMethod" @select="selectedMethod = $event" />
              </div>
              <div v-if="feeRate > 0" class="card p-6">
                <div class="space-y-2 text-sm">
                  <div class="flex justify-between">
                    <span class="text-gray-500 dark:text-gray-400">{{ t('payment.amountLabel') }}</span>
                    <span class="text-gray-900 dark:text-white">{{ formatCny(course.current_price) }}</span>
                  </div>
                  <div class="flex justify-between">
                    <span class="text-gray-500 dark:text-gray-400">{{ t('payment.fee') }} ({{ feeRate }}%)</span>
                    <span class="text-gray-900 dark:text-white">{{ formatCny(courseFeeAmount) }}</span>
                  </div>
                  <div class="flex justify-between border-t border-gray-200 pt-2 dark:border-dark-600">
                    <span class="font-medium text-gray-700 dark:text-gray-300">{{ t('payment.actualPay') }}</span>
                    <span class="text-lg font-bold text-primary-600 dark:text-primary-400">{{ formatCny(courseTotalAmount) }}</span>
                  </div>
                </div>
              </div>
              <label class="flex items-start gap-2 text-sm text-gray-600 dark:text-gray-300">
                <input v-model="courseAgree" type="checkbox" class="mt-0.5 h-4 w-4 shrink-0" data-testid="course-agree" />
                <span>{{ t('courses.checkout.agree') }}</span>
              </label>
              <button :class="['btn w-full py-3 text-base font-medium', paymentButtonClass]" :disabled="!canSubmitCourse || submitting" data-testid="course-pay" @click="confirmCourse">
                <span v-if="submitting" class="flex items-center justify-center gap-2">
                  <span class="h-4 w-4 animate-spin rounded-full border-2 border-white border-t-transparent"></span>
                  {{ t('common.processing') }}
                </span>
                <span v-else>{{ t('payment.createOrder') }} {{ formatCny(courseTotalAmount) }}</span>
              </button>
            </template>
            <button class="btn btn-secondary w-full" @click="leaveCourse">{{ t('common.cancel') }}</button>
          </template>
          <!-- 卡密商品 checkout (/purchase?goods=<slug>) -->
          <template v-else-if="goodsItem">
            <div class="card p-5" data-testid="goods-checkout">
              <p class="text-xs font-medium text-gray-400 dark:text-gray-500">{{ t('goods.checkout.label') }}</p>
              <h3 class="mt-1 text-lg font-bold text-gray-900 dark:text-white">{{ goodsItem.name }}</h3>
              <p v-if="goodsItem.subtitle" class="mt-0.5 text-sm text-gray-500 dark:text-gray-400">{{ goodsItem.subtitle }}</p>
              <div class="mt-2 flex items-baseline gap-2">
                <span v-if="goodsItem.original_price > goodsItem.price" class="text-sm text-gray-400 line-through">{{ formatCny(goodsItem.original_price) }}</span>
                <span class="text-2xl font-bold text-primary-600 dark:text-primary-400" data-testid="goods-checkout-price">{{ formatCny(goodsItem.price) }}</span>
              </div>
              <p class="mt-2 text-xs text-gray-500 dark:text-gray-400">⚡ {{ t('goods.checkout.hint') }}</p>
            </div>
            <div v-if="enabledMethods.length === 0" class="card py-16 text-center">
              <p class="text-gray-500 dark:text-gray-400">{{ t('payment.notAvailable') }}</p>
            </div>
            <template v-else>
              <div class="card p-6">
                <PaymentMethodSelector :methods="goodsMethodOptions" :selected="selectedMethod" @select="selectedMethod = $event" />
              </div>
              <div v-if="feeRate > 0" class="card p-6">
                <div class="space-y-2 text-sm">
                  <div class="flex justify-between">
                    <span class="text-gray-500 dark:text-gray-400">{{ t('payment.amountLabel') }}</span>
                    <span class="text-gray-900 dark:text-white">{{ formatCny(goodsItem.price) }}</span>
                  </div>
                  <div class="flex justify-between">
                    <span class="text-gray-500 dark:text-gray-400">{{ t('payment.fee') }} ({{ feeRate }}%)</span>
                    <span class="text-gray-900 dark:text-white">{{ formatCny(goodsFeeAmount) }}</span>
                  </div>
                  <div class="flex justify-between border-t border-gray-200 pt-2 dark:border-dark-600">
                    <span class="font-medium text-gray-700 dark:text-gray-300">{{ t('payment.actualPay') }}</span>
                    <span class="text-lg font-bold text-primary-600 dark:text-primary-400">{{ formatCny(goodsTotalAmount) }}</span>
                  </div>
                </div>
              </div>
              <label class="flex items-start gap-2 text-sm text-gray-600 dark:text-gray-300">
                <input v-model="goodsAgree" type="checkbox" class="mt-0.5 h-4 w-4 shrink-0" data-testid="goods-agree" />
                <span>{{ t('goods.checkout.agree') }}</span>
              </label>
              <button :class="['btn w-full py-3 text-base font-medium', paymentButtonClass]" :disabled="!canSubmitGoods || submitting" data-testid="goods-pay" @click="confirmGoods">
                <span v-if="submitting" class="flex items-center justify-center gap-2">
                  <span class="h-4 w-4 animate-spin rounded-full border-2 border-white border-t-transparent"></span>
                  {{ t('common.processing') }}
                </span>
                <span v-else>{{ t('payment.createOrder') }} {{ formatCny(goodsTotalAmount) }}</span>
              </button>
            </template>
            <button class="btn btn-secondary w-full" @click="leaveGoods">{{ t('common.cancel') }}</button>
          </template>
          <!-- 重置今日额度 checkout (/purchase?quota_reset=<groupId>) -->
          <template v-else-if="quotaResetQuote">
            <div class="card p-5" data-testid="quota-reset-checkout">
              <p class="text-xs font-medium text-gray-400 dark:text-gray-500">{{ t('quotaReset.checkout.label') }}</p>
              <h3 class="mt-1 text-lg font-bold text-gray-900 dark:text-white">{{ quotaResetQuote.group_name }}</h3>
              <div class="mt-2 flex items-baseline gap-2">
                <span class="text-2xl font-bold text-primary-600 dark:text-primary-400" data-testid="quota-reset-price">{{ formatCny(quotaResetQuote.price) }}</span>
              </div>
              <p class="mt-2 text-sm text-gray-600 dark:text-gray-300">{{ t('quotaReset.rule', { limit: formatUsdLimit(quotaResetQuote.daily_limit_usd) }) }}</p>
              <p v-if="quotaResetQuote.price_per_usd > 0" class="mt-1 text-xs text-gray-400 dark:text-gray-500" data-testid="quota-reset-price-rule">
                {{ t('quotaReset.priceRule', { limit: formatUsdLimit(quotaResetQuote.daily_limit_usd), coef: quotaResetQuote.price_per_usd, price: formatUsdLimit(quotaResetQuote.price) }) }}
              </p>
            </div>
            <div v-if="!quotaResetQuote.can_buy" class="card p-6 text-center text-sm text-gray-600 dark:text-gray-300" data-testid="quota-reset-reason">
              {{ quotaResetReasonText }}
            </div>
            <template v-else>
              <button
                v-if="quotaResetBalanceEnabled"
                :class="['btn w-full py-3 text-base font-medium', quotaResetBalanceEnough ? 'btn-primary' : 'btn-secondary']"
                :disabled="!quotaResetBalanceEnough || submitting"
                data-testid="quota-reset-balance-pay"
                @click="payQuotaResetWithBalance"
              >
                {{ t('quotaReset.checkout.payBalance', { balance: formatPaymentAmount(quotaResetBalance, DEFAULT_PAYMENT_CURRENCY) }) }} · {{ formatCny(quotaResetQuote.balance_price) }}
              </button>
              <p v-if="quotaResetBalanceEnabled && !quotaResetBalanceEnough" class="text-center text-xs text-gray-500 dark:text-gray-400">
                {{ t('quotaReset.checkout.balanceShort', { balance: formatPaymentAmount(quotaResetBalance, DEFAULT_PAYMENT_CURRENCY), price: formatPaymentAmount(quotaResetQuote.balance_price, DEFAULT_PAYMENT_CURRENCY) }) }}
              </p>
              <div v-if="enabledMethods.length === 0" class="card py-10 text-center">
                <p class="text-gray-500 dark:text-gray-400">{{ t('payment.notAvailable') }}</p>
              </div>
              <template v-else>
                <div class="card p-6">
                  <p class="mb-3 text-sm font-medium text-gray-700 dark:text-gray-300">{{ t('quotaReset.checkout.payOnline') }}</p>
                  <PaymentMethodSelector :methods="quotaResetMethodOptions" :selected="selectedMethod" @select="selectedMethod = $event" />
                </div>
                <div v-if="feeRate > 0" class="card p-6">
                  <div class="space-y-2 text-sm">
                    <div class="flex justify-between">
                      <span class="text-gray-500 dark:text-gray-400">{{ t('payment.amountLabel') }}</span>
                      <span class="text-gray-900 dark:text-white">{{ formatCny(quotaResetQuote.price) }}</span>
                    </div>
                    <div class="flex justify-between">
                      <span class="text-gray-500 dark:text-gray-400">{{ t('payment.fee') }} ({{ feeRate }}%)</span>
                      <span class="text-gray-900 dark:text-white">{{ formatCny(quotaResetFeeAmount) }}</span>
                    </div>
                    <div class="flex justify-between border-t border-gray-200 pt-2 dark:border-dark-600">
                      <span class="font-medium text-gray-700 dark:text-gray-300">{{ t('payment.actualPay') }}</span>
                      <span class="text-lg font-bold text-primary-600 dark:text-primary-400">{{ formatCny(quotaResetTotalAmount) }}</span>
                    </div>
                  </div>
                </div>
                <button :class="['btn w-full py-3 text-base font-medium', paymentButtonClass]" :disabled="!canSubmitQuotaReset || submitting" data-testid="quota-reset-pay" @click="confirmQuotaReset">
                  <span v-if="submitting" class="flex items-center justify-center gap-2">
                    <span class="h-4 w-4 animate-spin rounded-full border-2 border-white border-t-transparent"></span>
                    {{ t('common.processing') }}
                  </span>
                  <span v-else>{{ t('payment.createOrder') }} {{ formatCny(quotaResetTotalAmount) }}</span>
                </button>
              </template>
            </template>
            <button class="btn btn-secondary w-full" @click="leaveQuotaReset">{{ t('quotaReset.checkout.back') }}</button>
          </template>
          <!-- Top-up Tab -->
          <template v-else-if="activeTab === 'recharge'">
            <!-- Recharge Account Card -->
            <div class="card p-5">
              <p class="text-xs font-medium text-gray-400 dark:text-gray-500">{{ t('payment.rechargeAccount') }}</p>
              <p class="mt-1 text-base font-semibold text-gray-900 dark:text-white">{{ user?.username || '' }}</p>
              <p class="mt-0.5 text-sm font-medium text-green-600 dark:text-green-400">{{ t('payment.currentBalance') }}: {{ user?.balance?.toFixed(2) || '0.00' }}</p>
            </div>
            <div v-if="enabledMethods.length === 0" class="card py-16 text-center">
              <p class="text-gray-500 dark:text-gray-400">{{ t('payment.notAvailable') }}</p>
            </div>
            <template v-else>
            <div v-if="firstTopup" class="rounded-xl border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-900 dark:border-amber-800/60 dark:bg-amber-900/20 dark:text-amber-100" data-testid="first-topup-banner">
              <span class="font-semibold">🎁 {{ t('payment.firstTopup.title', { percent: firstTopup.percent }) }}</span>
              <span class="ml-1 text-xs text-amber-800/80 dark:text-amber-200/80">{{ firstTopupTerms }}</span>
            </div>
            <div class="card p-6">
              <AmountInput
                v-model="amount"
                :amounts="[10, 20, 50, 100, 200, 500, 1000, 2000, 5000]"
                :min="globalMinAmount"
                :max="globalMaxAmount"
              />
              <p v-if="amountError" class="mt-2 text-xs text-amber-600 dark:text-amber-300">{{ amountError }}</p>
            </div>
            <div v-if="enabledMethods.length >= 1" class="card p-6">
              <PaymentMethodSelector
                :methods="methodOptions"
                :selected="selectedMethod"
                @select="selectedMethod = $event"
              />
            </div>
            <div v-if="validAmount > 0" class="card p-6">
              <div class="space-y-2 text-sm">
                <div class="flex justify-between">
                  <span class="text-gray-500 dark:text-gray-400">{{ t('payment.paymentAmount') }}</span>
                  <span class="text-gray-900 dark:text-white">{{ formatSelectedPaymentAmount(validAmount) }}</span>
                </div>
                <div v-if="feeRate > 0" class="flex justify-between">
                  <span class="text-gray-500 dark:text-gray-400">{{ t('payment.fee') }} ({{ feeRate }}%)</span>
                  <span class="text-gray-900 dark:text-white">{{ formatSelectedPaymentAmount(feeAmount) }}</span>
                </div>
                <div v-if="feeRate > 0" class="flex justify-between border-t border-gray-200 pt-2 dark:border-dark-600">
                  <span class="font-medium text-gray-700 dark:text-gray-300">{{ t('payment.actualPay') }}</span>
                  <span class="text-lg font-bold text-primary-600 dark:text-primary-400">{{ formatSelectedPaymentAmount(totalAmount) }}</span>
                </div>
                <div v-if="balanceRechargeMultiplier !== 1" class="flex justify-between" :class="{ 'border-t border-gray-200 pt-2 dark:border-dark-600': feeRate <= 0 }">
                  <span class="text-gray-500 dark:text-gray-400">{{ t('payment.creditedBalance') }}</span>
                  <span class="text-gray-900 dark:text-white">${{ creditedAmount.toFixed(2) }}</span>
                </div>
                <div v-if="firstTopupBonus > 0" class="flex justify-between" data-testid="first-topup-bonus">
                  <span class="text-amber-700 dark:text-amber-300">🎁 {{ t('payment.firstTopup.bonus') }}</span>
                  <span class="font-medium text-amber-700 dark:text-amber-300">+${{ firstTopupBonus.toFixed(2) }}</span>
                </div>
                <p v-if="balanceRechargeMultiplier !== 1" class="border-t border-gray-200 pt-2 text-xs text-gray-500 dark:border-dark-600 dark:text-gray-400">
                  {{ t('payment.rechargeRatePreview', { currency: selectedCurrency, usd: balanceRechargeMultiplier.toFixed(2) }) }}
                </p>
              </div>
            </div>
            <button :class="['btn w-full py-3 text-base font-medium', paymentButtonClass]" :disabled="!canSubmit || submitting" @click="handleSubmitRecharge">
              <span v-if="submitting" class="flex items-center justify-center gap-2">
                <span class="h-4 w-4 animate-spin rounded-full border-2 border-white border-t-transparent"></span>
                {{ t('common.processing') }}
              </span>
              <span v-else>{{ t('payment.createOrder') }} {{ formatSelectedPaymentAmount(totalAmount) }}</span>
            </button>
            </template>
          </template>
          <!-- Subscribe Tab -->
          <template v-else-if="activeTab === 'subscription'">
            <!-- Subscription confirm (inline, replaces plan list) -->
            <template v-if="selectedPlan">
              <div class="card p-5">
                <!-- Header: platform badge + plan name -->
                <div class="mb-3 flex flex-wrap items-center gap-2">
                  <span :class="['rounded-md border px-2 py-0.5 text-xs font-medium', planBadgeClass]">
                    {{ platformLabel(selectedPlan.group_platform || '') }}
                  </span>
                  <h3 class="text-lg font-bold text-gray-900 dark:text-white">{{ selectedPlan.name }}</h3>
                  <span v-if="selectedPlan.edu_discounted" class="rounded-md bg-emerald-50 px-2 py-0.5 text-xs font-medium text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300" data-testid="edu-price-badge">
                    🎓 {{ t('payment.balancePay.eduPrice') }}
                  </span>
                  <span v-if="selectedPlan.price_locked" class="rounded-md bg-violet-50 px-2 py-0.5 text-xs font-medium text-violet-700 dark:bg-violet-900/30 dark:text-violet-300" data-testid="locked-price-badge">
                    🔒 {{ t('payment.balancePay.lockedPrice') }}
                  </span>
                </div>
                <!-- Price -->
                <div class="flex items-baseline gap-2">
                  <span v-if="selectedPlan.original_price" class="text-sm text-gray-400 line-through dark:text-gray-500">
                    {{ formatSelectedSubscriptionPaymentAmount(selectedPlan.original_price) }}
                  </span>
                  <span :class="['text-3xl font-bold', planTextClass]">{{ formatSelectedSubscriptionPaymentAmount(selectedPlan.price) }}</span>
                  <span class="text-sm text-gray-500 dark:text-gray-400">/ {{ planValiditySuffix }}</span>
                </div>
                <!-- Description -->
                <p v-if="selectedPlan.description" class="mt-2 text-sm leading-relaxed text-gray-500 dark:text-gray-400">
                  {{ selectedPlan.description }}
                </p>
                <!-- Rate + Limits grid -->
                <div class="mt-3 grid grid-cols-2 gap-3">
                  <div>
                    <span class="text-xs text-gray-400 dark:text-gray-500">{{ t('payment.planCard.rate') }}</span>
                    <div class="flex items-baseline">
                      <span :class="['text-lg font-bold', planTextClass]">×{{ selectedPlan.rate_multiplier ?? 1 }}</span>
                    </div>
                  </div>
                  <div v-if="planHasPeakRate(selectedPlan)">
                    <span class="text-xs text-gray-400 dark:text-gray-500">{{ t('payment.planCard.peakRate') }}</span>
                    <div class="text-sm font-semibold text-amber-700 dark:text-amber-300">
                      {{ planPeakRateLabel(selectedPlan) }}
                    </div>
                  </div>
                  <div v-if="selectedPlan.daily_limit_usd != null">
                    <span class="text-xs text-gray-400 dark:text-gray-500">{{ t('payment.planCard.dailyLimit') }}</span>
                    <div class="text-lg font-semibold text-gray-800 dark:text-gray-200">${{ selectedPlan.daily_limit_usd }}</div>
                  </div>
                  <div v-if="selectedPlan.weekly_limit_usd != null">
                    <span class="text-xs text-gray-400 dark:text-gray-500">{{ t('payment.planCard.weeklyLimit') }}</span>
                    <div class="text-lg font-semibold text-gray-800 dark:text-gray-200">${{ selectedPlan.weekly_limit_usd }}</div>
                  </div>
                  <div v-if="selectedPlan.monthly_limit_usd != null">
                    <span class="text-xs text-gray-400 dark:text-gray-500">{{ t('payment.planCard.monthlyLimit') }}</span>
                    <div class="text-lg font-semibold text-gray-800 dark:text-gray-200">${{ selectedPlan.monthly_limit_usd }}</div>
                  </div>
                  <div v-if="selectedPlan.daily_limit_usd == null && selectedPlan.weekly_limit_usd == null && selectedPlan.monthly_limit_usd == null">
                    <span class="text-xs text-gray-400 dark:text-gray-500">{{ t('payment.planCard.quota') }}</span>
                    <div class="text-lg font-semibold text-gray-800 dark:text-gray-200">{{ t('payment.planCard.unlimited') }}</div>
                  </div>
                </div>
              </div>
              <!-- Pay with account balance (e.g. referral rewards transferred to balance) -->
              <div v-if="balancePayAvailable" class="card p-6" data-testid="balance-pay-card">
                <h4 class="mb-3 text-sm font-semibold text-gray-900 dark:text-white">{{ t('payment.balancePay.title') }}</h4>
                <div class="space-y-2 text-sm">
                  <div class="flex justify-between">
                    <span class="text-gray-500 dark:text-gray-400">{{ t('payment.balancePay.current') }}</span>
                    <span class="text-gray-900 dark:text-white">{{ currentBalance.toFixed(2) }}</span>
                  </div>
                  <div class="flex justify-between">
                    <span class="text-gray-500 dark:text-gray-400">{{ t('payment.balancePay.cost') }}</span>
                    <span class="font-medium text-gray-900 dark:text-white">{{ balanceCost.toFixed(2) }}</span>
                  </div>
                  <div v-if="balanceGap <= 0" class="flex justify-between border-t border-gray-200 pt-2 dark:border-dark-600">
                    <span class="text-gray-500 dark:text-gray-400">{{ t('payment.balancePay.after') }}</span>
                    <span class="text-gray-900 dark:text-white">{{ Math.max(0, currentBalance - balanceCost).toFixed(2) }}</span>
                  </div>
                </div>
                <p v-if="balanceGap > 0" class="mt-3 text-xs text-amber-600 dark:text-amber-400">
                  {{ t('payment.balancePay.insufficient', { gap: balanceGap.toFixed(2) }) }}
                  <button v-if="!checkout.balance_disabled" type="button" class="ml-1 font-medium underline" @click="goTopUp">{{ t('payment.balancePay.topUp') }}</button>
                </p>
                <button
                  type="button"
                  class="btn btn-secondary mt-4 w-full"
                  :disabled="balanceGap > 0 || submitting"
                  data-testid="balance-pay-button"
                  @click="showBalanceConfirm = true"
                >
                  {{ t('payment.balancePay.button', { amount: balanceCost.toFixed(2) }) }}
                </button>
              </div>
              <div v-if="enabledMethods.length >= 1" class="card p-6">
                <PaymentMethodSelector
                  :methods="subMethodOptions"
                  :selected="selectedMethod"
                  @select="selectedMethod = $event"
                />
              </div>
              <div v-if="feeRate > 0 && selectedPlan.price > 0" class="card p-6">
                <div class="space-y-2 text-sm">
                  <div class="flex justify-between">
                    <span class="text-gray-500 dark:text-gray-400">{{ t('payment.amountLabel') }}</span>
                    <span class="text-gray-900 dark:text-white">{{ formatSelectedPaymentAmount(subPaymentAmount) }}</span>
                  </div>
                  <div class="flex justify-between">
                    <span class="text-gray-500 dark:text-gray-400">{{ t('payment.fee') }} ({{ feeRate }}%)</span>
                    <span class="text-gray-900 dark:text-white">{{ formatSelectedPaymentAmount(subFeeAmount) }}</span>
                  </div>
                  <div class="flex justify-between border-t border-gray-200 pt-2 dark:border-dark-600">
                    <span class="font-medium text-gray-700 dark:text-gray-300">{{ t('payment.actualPay') }}</span>
                    <span class="text-lg font-bold text-primary-600 dark:text-primary-400">{{ formatSelectedPaymentAmount(subTotalAmount) }}</span>
                  </div>
                </div>
              </div>
              <button :class="['btn w-full py-3 text-base font-medium', paymentButtonClass]" :disabled="!canSubmitSubscription || submitting" @click="confirmSubscribe">
                <span v-if="submitting" class="flex items-center justify-center gap-2">
                  <span class="h-4 w-4 animate-spin rounded-full border-2 border-white border-t-transparent"></span>
                  {{ t('common.processing') }}
                </span>
                <span v-else>{{ t('payment.createOrder') }} {{ formatSelectedPaymentAmount(subTotalAmount) }}</span>
              </button>
              <button class="btn btn-secondary w-full" @click="selectedPlan = null">{{ t('common.cancel') }}</button>
            </template>
            <!-- Plan list -->
            <template v-else>
              <EduVerifyCard v-if="!checkout.edu_discount_active" @verified="reloadCheckoutPrices" />
              <div v-if="checkout.plans.length === 0" class="card py-16 text-center">
                <Icon name="gift" size="xl" class="mx-auto mb-3 text-gray-300 dark:text-dark-600" />
                <p class="text-gray-500 dark:text-gray-400">{{ t('payment.noPlans') }}</p>
              </div>
              <p v-if="priceLockGraceDays !== null && checkout.plans.length" class="rounded-lg bg-violet-50 px-3 py-2 text-sm text-violet-800 dark:bg-violet-900/20 dark:text-violet-200" data-testid="price-lock-notice">
                🔒 {{ t('payment.priceLockNotice', { days: priceLockGraceDays }) }}
              </p>
              <div v-if="checkout.plans.length" :class="planGridClass">
                <SubscriptionPlanCard v-for="plan in checkout.plans" :key="plan.id" :plan="plan" :active-subscriptions="activeSubscriptions" @select="selectPlan" />
              </div>
              <!-- Active subscriptions (compact, below plan list) -->
              <div v-if="activeSubscriptions.length > 0">
                <p class="mb-2 text-xs font-medium text-gray-400 dark:text-gray-500">{{ t('payment.activeSubscription') }}</p>
                <div class="space-y-2">
                  <div v-for="sub in activeSubscriptions" :key="sub.id"
                    class="flex items-center gap-3 rounded-xl border border-gray-100 bg-white px-3 py-2 dark:border-dark-700 dark:bg-dark-800">
                    <div :class="['h-6 w-1 shrink-0 rounded-full', platformAccentBarClass(sub.group?.platform || '')]" />
                    <div class="min-w-0 flex-1">
                      <div class="flex items-center gap-1.5">
                        <span class="truncate text-xs font-semibold text-gray-900 dark:text-white">{{ sub.group?.name || t('payment.groupFallback', { id: sub.group_id }) }}</span>
                        <span :class="['shrink-0 rounded-full px-1.5 py-0.5 text-[9px] font-medium', platformBadgeLightClass(sub.group?.platform || '')]">{{ platformLabel(sub.group?.platform || '') }}</span>
                      </div>
                      <div class="flex flex-wrap gap-x-3 text-[11px] text-gray-400 dark:text-gray-500">
                        <span>{{ t('payment.planCard.rate') }}: ×{{ sub.group?.rate_multiplier ?? 1 }}</span>
                        <span v-if="subscriptionHasPeakRate(sub)">{{ t('payment.planCard.peakRate') }}: {{ subscriptionPeakRateLabel(sub) }}</span>
                        <span v-if="sub.group?.daily_limit_usd == null && sub.group?.weekly_limit_usd == null && sub.group?.monthly_limit_usd == null">{{ t('payment.planCard.quota') }}: {{ t('payment.planCard.unlimited') }}</span>
                        <span v-if="sub.expires_at">{{ t('userSubscriptions.daysRemaining', { days: getDaysRemaining(sub.expires_at) }) }}</span>
                        <span v-else>{{ t('userSubscriptions.noExpiration') }}</span>
                      </div>
                    </div>
                    <span class="badge badge-success shrink-0 text-[10px]">{{ t('userSubscriptions.status.active') }}</span>
                  </div>
                </div>
              </div>
            </template>
          </template>
        </template>
        <div v-if="(checkout.help_text || checkout.help_image_url) && paymentPhase === 'select' && !selectedPlan" class="card p-4">
          <div class="flex flex-col items-center gap-3">
            <img v-if="checkout.help_image_url" :src="checkout.help_image_url" alt=""
              class="h-40 max-w-full cursor-pointer rounded-lg object-contain transition-opacity hover:opacity-80"
              @click="previewImage = checkout.help_image_url" />
            <p v-if="checkout.help_text" class="text-center text-sm text-gray-500 dark:text-gray-400">{{ checkout.help_text }}</p>
          </div>
        </div>
      </template>
    </div>
    <!-- Renewal Plan Selection Modal -->
    <Teleport to="body">
      <Transition name="modal">
        <div v-if="showRenewalModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/60 backdrop-blur-sm p-4" @click.self="closeRenewalModal">
          <div class="relative flex max-h-full w-full max-w-lg flex-col rounded-2xl border border-gray-200 bg-white p-6 shadow-2xl dark:border-dark-700 dark:bg-dark-900">
            <!-- Close button -->
            <button class="absolute right-4 top-4 rounded-lg p-1 text-gray-400 transition-colors hover:bg-gray-100 hover:text-gray-600 dark:hover:bg-dark-700 dark:hover:text-gray-200" @click="closeRenewalModal">
              <svg class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2"><path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" /></svg>
            </button>
            <h3 class="mb-4 shrink-0 text-lg font-semibold text-gray-900 dark:text-white">{{ t('payment.selectPlan') }}</h3>
            <div class="min-h-0 space-y-4 overflow-y-auto">
              <SubscriptionPlanCard v-for="plan in renewalPlans" :key="plan.id" :plan="plan" :active-subscriptions="activeSubscriptions" @select="selectPlanFromModal" />
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>
    <ConfirmDialog
      :show="showBalanceConfirm"
      :title="t('payment.balancePay.confirmTitle')"
      :message="t('payment.balancePay.confirmMessage', { amount: balanceCost.toFixed(2), plan: selectedPlan?.name || '' })"
      @confirm="confirmBalancePurchase"
      @cancel="showBalanceConfirm = false"
    />
    <!-- Image Preview Overlay -->
    <Teleport to="body">
      <Transition name="modal">
        <div v-if="previewImage" class="fixed inset-0 z-[60] flex items-center justify-center bg-black/70 backdrop-blur-sm" @click="previewImage = ''">
          <img :src="previewImage" alt="" class="max-h-[85vh] max-w-[90vw] rounded-xl object-contain shadow-2xl" />
        </div>
      </Transition>
    </Teleport>
  </AppLayout>
</template>

<script setup lang="ts">
import { track } from '@/utils/analytics'
import { ref, computed, onMounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { usePaymentStore } from '@/stores/payment'
import { useSubscriptionStore } from '@/stores/subscriptions'
import { useAppStore } from '@/stores'
import { paymentAPI } from '@/api/payment'
import { extractApiErrorMessage, extractI18nErrorMessage } from '@/utils/apiError'
import { isMobileDevice } from '@/utils/device'
import { hasPeakRate, formatPeakRateWindow, serverTimezoneLabel, type PeakRateFields } from '@/utils/peak-rate'
import type { SubscriptionPlan, CheckoutInfoResponse, CreateOrderResult, OrderType, QuotaResetQuote } from '@/types/payment'
import AppLayout from '@/components/layout/AppLayout.vue'
import AmountInput from '@/components/payment/AmountInput.vue'
import PaymentMethodSelector from '@/components/payment/PaymentMethodSelector.vue'
import { METHOD_ORDER, getPaymentPopupFeatures, isBuiltInAlipayMethod, isBuiltInWxpayMethod } from '@/components/payment/providerConfig'
import {
  PAYMENT_RECOVERY_STORAGE_KEY,
  buildCreateOrderPayload,
  clearPaymentRecoverySnapshot,
  decidePaymentLaunch,
  getVisibleMethods,
  normalizeVisibleMethod,
  readPaymentRecoverySnapshot,
  type PaymentRecoverySnapshot,
  writePaymentRecoverySnapshot,
} from '@/components/payment/paymentFlow'
import { platformAccentBarClass, platformBadgeLightClass, platformBadgeClass, platformTextClass, platformLabel } from '@/utils/platformColors'
import SubscriptionPlanCard from '@/components/payment/SubscriptionPlanCard.vue'
import PaymentStatusPanel from '@/components/payment/PaymentStatusPanel.vue'
import Icon from '@/components/icons/Icon.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import EduVerifyCard from '@/components/user/growth/EduVerifyCard.vue'
import { growthAPI } from '@/api/growth'
import { DEFAULT_PAYMENT_CURRENCY, formatPaymentAmount, normalizePaymentCurrency } from '@/components/payment/currency'
import { planValiditySuffix as validitySuffixOf } from '@/components/payment/validity'
import type { PaymentMethodOption } from '@/components/payment/PaymentMethodSelector.vue'
import { buildPaymentErrorToastMessage, describePaymentScenarioError } from './paymentUx'
import { hasWechatResumeQuery, parseWechatResumeRoute, stripWechatResumeQuery } from './paymentWechatResume'
import { getCourse, strikePrice, type Course } from '@/api/courses'
import { getGoods, type GoodsProduct } from '@/api/goods'
import { getCanvasMembership, type CanvasMembershipPlan, type CanvasMembershipStatus } from '@/api/canvasMembership'

const i18n = useI18n()
const { t } = i18n
const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const paymentStore = usePaymentStore()
const subscriptionStore = useSubscriptionStore()
const appStore = useAppStore()

const user = computed(() => authStore.user)
const activeSubscriptions = computed(() => subscriptionStore.activeSubscriptions)

function getDaysRemaining(expiresAt: string): number {
  const diff = new Date(expiresAt).getTime() - Date.now()
  return Math.max(0, Math.ceil(diff / (1000 * 60 * 60 * 24)))
}

function subscriptionHasPeakRate(sub: { group?: PeakRateFields | null }): boolean {
  return hasPeakRate(sub.group)
}

function subscriptionPeakRateLabel(sub: { group?: PeakRateFields | null }): string {
  return formatPeakRateWindow(sub.group, serverTimezoneLabel(appStore.cachedPublicSettings?.server_utc_offset))
}

const loading = ref(true)
const submitting = ref(false)
const errorMessage = ref('')
const errorHintMessage = ref('')
const activeTab = ref<'recharge' | 'subscription'>('recharge')
const amount = ref<number | null>(null)
const selectedMethod = ref('')
const selectedPlan = ref<SubscriptionPlan | null>(null)
const previewImage = ref('')

const paymentPhase = ref<'select' | 'paying'>('select')

interface CreateOrderOptions {
  courseId?: number
  membershipTerms?: boolean
  openid?: string
  wechatResumeToken?: string
  paymentType?: string
  isResume?: boolean
  mobileQrFallbackAttempted?: boolean
}

interface WeixinJSBridgeLike {
  invoke(
    action: string,
    payload: Record<string, unknown>,
    callback: (result: Record<string, unknown>) => void,
  ): void
}

function emptyPaymentState(): PaymentRecoverySnapshot {
  return {
    orderId: 0,
    amount: 0,
    qrCode: '',
    expiresAt: '',
    paymentType: '',
    payUrl: '',
    outTradeNo: '',
    clientSecret: '',
    intentId: '',
    currency: '',
    countryCode: '',
    paymentEnv: '',
    payAmount: 0,
    orderType: '',
    paymentMode: '',
    resumeToken: '',
    alipayMobilePrecreateDeepLink: false,
    createdAt: 0,
  }
}

function getWeixinJSBridge(): WeixinJSBridgeLike | undefined {
  return (window as Window & { WeixinJSBridge?: WeixinJSBridgeLike }).WeixinJSBridge
}

function waitForWeixinJSBridge(timeoutMs = 4000): Promise<WeixinJSBridgeLike | null> {
  const existing = getWeixinJSBridge()
  if (existing) return Promise.resolve(existing)

  return new Promise((resolve) => {
    let settled = false
    const finish = (bridge: WeixinJSBridgeLike | null) => {
      if (settled) return
      settled = true
      document.removeEventListener('WeixinJSBridgeReady', handleReady)
      document.removeEventListener('onWeixinJSBridgeReady', handleReady)
      window.clearTimeout(timer)
      resolve(bridge)
    }
    const handleReady = () => finish(getWeixinJSBridge() ?? null)
    const timer = window.setTimeout(() => finish(getWeixinJSBridge() ?? null), timeoutMs)
    document.addEventListener('WeixinJSBridgeReady', handleReady, false)
    document.addEventListener('onWeixinJSBridgeReady', handleReady, false)
  })
}

async function invokeWechatJsapiPayment(payload: Record<string, unknown>): Promise<Record<string, unknown>> {
  const bridge = await waitForWeixinJSBridge()
  if (!bridge) {
    throw new Error('WECHAT_JSAPI_UNAVAILABLE')
  }
  return new Promise((resolve) => {
    bridge.invoke('getBrandWCPayRequest', payload, (result) => resolve(result || {}))
  })
}

const paymentState = ref<PaymentRecoverySnapshot>(emptyPaymentState())

function persistRecoverySnapshot(snapshot: PaymentRecoverySnapshot) {
  if (typeof window === 'undefined' || !snapshot.orderId) return
  writePaymentRecoverySnapshot(window.localStorage, snapshot, PAYMENT_RECOVERY_STORAGE_KEY)
}

function removeRecoverySnapshot() {
  if (typeof window === 'undefined') return
  clearPaymentRecoverySnapshot(window.localStorage, PAYMENT_RECOVERY_STORAGE_KEY)
}

function resetPayment() {
  paymentPhase.value = 'select'
  paymentState.value = emptyPaymentState()
  removeRecoverySnapshot()
}

async function redirectToPaymentResult(state: PaymentRecoverySnapshot): Promise<void> {
  const query: Record<string, string | undefined> = {}
  if (state.orderId > 0) {
    query.order_id = String(state.orderId)
  }
  if (state.outTradeNo) {
    query.out_trade_no = state.outTradeNo
  }
  if (state.resumeToken) {
    query.resume_token = state.resumeToken
  }
  await router.push({
    path: '/payment/result',
    query,
  })
}

function buildWechatOAuthAuthorizeUrl(
  authorizeUrl: string,
  context: { paymentType: string; orderType: OrderType; planId?: number; courseId?: number; orderAmount: number },
): string {
  const normalizedUrl = authorizeUrl.trim()
  if (!normalizedUrl || typeof window === 'undefined') {
    return normalizedUrl
  }

  try {
    const targetUrl = new URL(normalizedUrl, window.location.origin)
    const redirectPath = targetUrl.searchParams.get('redirect') || '/purchase'
    const redirectUrl = new URL(redirectPath, window.location.origin)
    const paymentType = normalizeVisibleMethod(context.paymentType) || context.paymentType.trim() || 'wxpay'

    redirectUrl.searchParams.set('payment_type', paymentType)
    redirectUrl.searchParams.set('order_type', context.orderType)

    if (context.planId) {
      redirectUrl.searchParams.set('plan_id', String(context.planId))
    } else {
      redirectUrl.searchParams.delete('plan_id')
    }
    if (context.courseId) {
      redirectUrl.searchParams.set('course_id', String(context.courseId))
    } else {
      redirectUrl.searchParams.delete('course_id')
    }

    if (context.orderAmount > 0) {
      redirectUrl.searchParams.set('amount', String(context.orderAmount))
    } else {
      redirectUrl.searchParams.delete('amount')
    }

    targetUrl.searchParams.set('redirect', `${redirectUrl.pathname}${redirectUrl.search}`)
    return targetUrl.toString()
  } catch {
    return normalizedUrl
  }
}

function onPaymentDone() {
  const wasSubscription = paymentState.value.orderType === 'subscription'
  resetPayment()
  selectedPlan.value = null
  if (wasSubscription) {
    subscriptionStore.fetchActiveSubscriptions(true).catch(() => {})
  }
}

async function onPaymentSuccess() {
  const completedPayment = { ...paymentState.value }
  removeRecoverySnapshot()
  authStore.refreshUser()
  if (paymentState.value.orderType === 'subscription') {
    subscriptionStore.fetchActiveSubscriptions(true).catch(() => {})
  }
  await redirectToPaymentResult(completedPayment)
}

function onPaymentSettled() {
  removeRecoverySnapshot()
}

// All checkout data from single API call
const checkout = ref<CheckoutInfoResponse>({
  methods: {}, global_min: 0, global_max: 0,
  plans: [], balance_disabled: false, balance_recharge_multiplier: 1, subscription_usd_to_cny_rate: 0, recharge_fee_rate: 0, help_text: '', help_image_url: '', stripe_publishable_key: '',
})

const tabs = computed(() => {
  const result: { key: 'recharge' | 'subscription'; label: string }[] = []
  if (!checkout.value.balance_disabled) result.push({ key: 'recharge', label: t('payment.tabTopUp') })
  result.push({ key: 'subscription', label: t('payment.tabSubscribe') })
  return result
})

const visibleMethods = computed(() => getVisibleMethods(checkout.value.methods))
const enabledMethods = computed(() => Object.keys(visibleMethods.value))
const validAmount = computed(() => amount.value ?? 0)
const balanceRechargeMultiplier = computed(() => {
  const multiplier = checkout.value.balance_recharge_multiplier
  return Number.isFinite(multiplier) && multiplier > 0 ? multiplier : 1
})
// 订阅 CNY 换算汇率（1 USD = X CNY）。0 = 未配置，订阅保持 price 直付（与后端 opt-in 条件严格镜像）。
const subscriptionUsdToCnyRate = computed(() => {
  const rate = checkout.value.subscription_usd_to_cny_rate
  return Number.isFinite(rate) && rate > 0 ? rate : 0
})
const creditedAmount = computed(() => Math.round((validAmount.value * balanceRechargeMultiplier.value) * 100) / 100)

// Adaptive grid: center single card, 2-col for 2 plans, 3-col for 3+
const planGridClass = computed(() => {
  const n = checkout.value.plans.length
  if (n <= 2) return 'grid grid-cols-1 gap-5 sm:grid-cols-2'
  return 'grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-3'
})

// Check if an amount fits a method's [min, max]. 0 = no limit.
function amountFitsMethod(amt: number, methodType: string): boolean {
  if (amt <= 0) return true
  const ml = visibleMethods.value[methodType]
  if (!ml) return false
  if (ml.single_min > 0 && amt < ml.single_min) return false
  if (ml.single_max > 0 && amt > ml.single_max) return false
  return true
}

// Visible methods decide the amount range shown to users.
const globalMinAmount = computed(() => {
  const limits = Object.values(visibleMethods.value)
  if (limits.length === 0) return 0
  if (limits.some(limit => limit.single_min <= 0)) return 0
  return Math.min(...limits.map(limit => limit.single_min))
})
const globalMaxAmount = computed(() => {
  const limits = Object.values(visibleMethods.value)
  if (limits.length === 0) return 0
  if (limits.some(limit => limit.single_max <= 0)) return 0
  return Math.max(...limits.map(limit => limit.single_max))
})

// Selected method's limits (for validation and error messages)
const selectedLimit = computed(() => visibleMethods.value[selectedMethod.value])
const selectedCurrency = computed(() => normalizePaymentCurrency(selectedLimit.value?.currency))
const localeCode = computed(() => {
  const raw = i18n.locale as unknown
  if (typeof raw === 'string') return raw
  if (raw && typeof raw === 'object' && 'value' in raw) {
    return String((raw as { value?: string }).value || '')
  }
  return undefined
})

function currencyFractionDigits(currency: string): number {
  try {
    return new Intl.NumberFormat(undefined, {
      style: 'currency',
      currency,
    }).resolvedOptions().maximumFractionDigits ?? 2
  } catch {
    return 2
  }
}

function roundPaymentAmount(value: number, currency: string): number {
  if (!Number.isFinite(value)) return 0
  const factor = 10 ** currencyFractionDigits(currency)
  return Math.round(value * factor) / factor
}

function ceilPaymentAmount(value: number, currency: string): number {
  if (!Number.isFinite(value)) return 0
  const factor = 10 ** currencyFractionDigits(currency)
  return Math.ceil(value * factor) / factor
}

function subscriptionPaymentAmountForCurrency(value: number, currency: string): number {
  const rate = subscriptionUsdToCnyRate.value
  if (rate <= 0 || currency !== DEFAULT_PAYMENT_CURRENCY) return roundPaymentAmount(value, currency)
  return roundPaymentAmount(value * rate, currency)
}

function formatSelectedPaymentAmount(value: number): string {
  return formatPaymentAmount(value, selectedCurrency.value, localeCode.value)
}

function formatSelectedSubscriptionPaymentAmount(value: number): string {
  return formatSelectedPaymentAmount(subscriptionPaymentAmountForCurrency(value, selectedCurrency.value))
}

const methodOptions = computed<PaymentMethodOption[]>(() =>
  enabledMethods.value.map((type) => {
    const ml = visibleMethods.value[type]
    return {
      type,
      display_name: ml?.display_name,
      fee_rate: ml?.fee_rate ?? 0,
      available: ml?.available !== false && amountFitsMethod(validAmount.value, type),
    }
  })
)

const feeRate = computed(() => checkout.value?.recharge_fee_rate ?? 0)
const feeAmount = computed(() =>
  feeRate.value > 0 && validAmount.value > 0
    ? Math.ceil(((validAmount.value * feeRate.value) / 100) * 100) / 100
    : 0
)
const totalAmount = computed(() =>
  feeRate.value > 0 && validAmount.value > 0
    ? Math.round((validAmount.value + feeAmount.value) * 100) / 100
    : validAmount.value
)

const amountError = computed(() => {
  if (validAmount.value <= 0) return ''
  // No method can handle this amount
  if (!enabledMethods.value.some((m) => amountFitsMethod(validAmount.value, m))) {
    return t('payment.amountNoMethod')
  }
  // Selected method can't handle this amount (but others can)
  const ml = selectedLimit.value
  if (ml) {
    if (ml.single_min > 0 && validAmount.value < ml.single_min) return t('payment.amountTooLow', { min: formatSelectedPaymentAmount(ml.single_min) })
    if (ml.single_max > 0 && validAmount.value > ml.single_max) return t('payment.amountTooHigh', { max: formatSelectedPaymentAmount(ml.single_max) })
  }
  return ''
})

const canSubmit = computed(() =>
  validAmount.value > 0
    && amountFitsMethod(validAmount.value, selectedMethod.value)
    && selectedLimit.value?.available !== false
)

const subPaymentAmount = computed(() => {
  const price = selectedPlan.value?.price ?? 0
  return subscriptionPaymentAmountForCurrency(price, selectedCurrency.value)
})

const subFeeAmount = computed(() => {
  if (feeRate.value <= 0 || subPaymentAmount.value <= 0) return 0
  return ceilPaymentAmount((subPaymentAmount.value * feeRate.value) / 100, selectedCurrency.value)
})

const subTotalAmount = computed(() => {
  if (feeRate.value <= 0 || subPaymentAmount.value <= 0) return subPaymentAmount.value
  return roundPaymentAmount(subPaymentAmount.value + subFeeAmount.value, selectedCurrency.value)
})

function subscriptionTotalAmountForCurrency(value: number, currency: string): number {
  const paymentAmount = subscriptionPaymentAmountForCurrency(value, currency)
  if (feeRate.value <= 0 || paymentAmount <= 0) return paymentAmount
  const fee = ceilPaymentAmount((paymentAmount * feeRate.value) / 100, currency)
  return roundPaymentAmount(paymentAmount + fee, currency)
}

// Subscription-specific: method options based on gateway pay amount
const subMethodOptions = computed<PaymentMethodOption[]>(() => {
  const price = selectedPlan.value?.price ?? 0
  return enabledMethods.value.map((type) => {
    const ml = visibleMethods.value[type]
    const currency = normalizePaymentCurrency(ml?.currency)
    return {
      type,
      display_name: ml?.display_name,
      fee_rate: ml?.fee_rate ?? 0,
      available: ml?.available !== false && amountFitsMethod(subscriptionTotalAmountForCurrency(price, currency), type),
    }
  })
})

const canSubmitSubscription = computed(() =>
  selectedPlan.value !== null
    && amountFitsMethod(subTotalAmount.value, selectedMethod.value)
    && selectedLimit.value?.available !== false
)

// Auto-switch to first available method when current selection can't handle the amount
watch(() => [validAmount.value, selectedMethod.value] as const, ([amt, method]) => {
  if (amt <= 0 || amountFitsMethod(amt, method)) return
  const available = enabledMethods.value.find((m) => amountFitsMethod(amt, m))
  if (available) selectedMethod.value = available
})

// Payment button class: follows selected payment method color
const paymentButtonClass = computed(() => {
  const m = selectedMethod.value
  if (!m) return 'btn-primary'
  if (isBuiltInAlipayMethod(m)) return 'btn-alipay'
  if (isBuiltInWxpayMethod(m)) return 'btn-wxpay'
  if (m === 'stripe') return 'btn-stripe'
  if (m === 'airwallex') return 'btn-airwallex'
  return 'btn-primary'
})

// Subscription confirm: platform accent colors (clean card, no gradient)
const planBadgeClass = computed(() => platformBadgeClass(selectedPlan.value?.group_platform || ''))
const planTextClass = computed(() => platformTextClass(selectedPlan.value?.group_platform || ''))

// Renewal modal state
const showRenewalModal = ref(false)
const renewGroupId = ref<number | null>(null)
const renewalPlans = computed(() => {
  if (renewGroupId.value == null) return []
  return checkout.value.plans.filter(p => p.group_id === renewGroupId.value)
})

const planValiditySuffix = computed(() => {
  if (!selectedPlan.value) return ''
  return validitySuffixOf(selectedPlan.value, t)
})

function planHasPeakRate(plan: SubscriptionPlan): boolean {
  return hasPeakRate(plan)
}

function planPeakRateLabel(plan: SubscriptionPlan): string {
  return formatPeakRateWindow(plan, serverTimezoneLabel(appStore.cachedPublicSettings?.server_utc_offset))
}

// --- Course checkout (/purchase?course=<slug>) ---
const course = ref<Course | null>(null)
const courseAgree = ref(false)

// Courses are priced and paid in CNY.
function formatCny(value: number): string {
  return formatPaymentAmount(value, DEFAULT_PAYMENT_CURRENCY, localeCode.value)
}

const courseFeeAmount = computed(() => {
  const price = course.value?.current_price ?? 0
  if (feeRate.value <= 0 || price <= 0) return 0
  return ceilPaymentAmount((price * feeRate.value) / 100, DEFAULT_PAYMENT_CURRENCY)
})
const courseTotalAmount = computed(() => roundPaymentAmount((course.value?.current_price ?? 0) + courseFeeAmount.value, DEFAULT_PAYMENT_CURRENCY))

const courseMethodOptions = computed<PaymentMethodOption[]>(() =>
  enabledMethods.value.map((type) => {
    const ml = visibleMethods.value[type]
    return {
      type,
      display_name: ml?.display_name,
      fee_rate: ml?.fee_rate ?? 0,
      available: ml?.available !== false
        && normalizePaymentCurrency(ml?.currency) === DEFAULT_PAYMENT_CURRENCY
        && amountFitsMethod(courseTotalAmount.value, type),
    }
  })
)

const canSubmitCourse = computed(() =>
  course.value !== null
    && courseAgree.value
    && courseMethodOptions.value.some(m => m.type === selectedMethod.value && m.available)
)

async function confirmCourse() {
  if (!course.value || !canSubmitCourse.value || submitting.value) return
  await createOrder(course.value.current_price, 'course', undefined, { courseId: course.value.id })
}

// After edu.cn verification the course price drops; the order is priced by the server anyway.
async function reloadCourse() {
  if (!course.value) return
  try {
    course.value = await getCourse(course.value.slug)
  } catch {
    // keep the shown price
  }
}

function leaveCourse() {
  const slug = course.value?.slug
  course.value = null
  router.push(slug ? `/courses/${slug}` : '/courses')
}

// Opens the course checkout; a bought course goes to 我的课程 instead.
async function loadCourseFromQuery(): Promise<void> {
  const slug = typeof route.query.course === 'string' ? route.query.course.trim() : ''
  if (!slug) return
  try {
    const found = await getCourse(slug)
    if (found.owned) {
      appStore.showInfo(t('courses.checkout.owned'))
      await router.replace('/my-courses')
      return
    }
    course.value = found
    // Pick a CNY method when the default one is not.
    const usable = courseMethodOptions.value.find(m => m.available)
    if (usable && !courseMethodOptions.value.some(m => m.type === selectedMethod.value && m.available)) {
      selectedMethod.value = usable.type
    }
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('courses.loadFailed')))
  }
}

// --- 卡密商品 checkout (/purchase?goods=<slug>) ---
const goodsItem = ref<GoodsProduct | null>(null)
const goodsAgree = ref(false)

const goodsFeeAmount = computed(() => {
  const price = goodsItem.value?.price ?? 0
  if (feeRate.value <= 0 || price <= 0) return 0
  return ceilPaymentAmount((price * feeRate.value) / 100, DEFAULT_PAYMENT_CURRENCY)
})
const goodsTotalAmount = computed(() => roundPaymentAmount((goodsItem.value?.price ?? 0) + goodsFeeAmount.value, DEFAULT_PAYMENT_CURRENCY))

const goodsMethodOptions = computed<PaymentMethodOption[]>(() =>
  enabledMethods.value.map((type) => {
    const ml = visibleMethods.value[type]
    return {
      type,
      display_name: ml?.display_name,
      fee_rate: ml?.fee_rate ?? 0,
      available: ml?.available !== false
        && normalizePaymentCurrency(ml?.currency) === DEFAULT_PAYMENT_CURRENCY
        && amountFitsMethod(goodsTotalAmount.value, type),
    }
  })
)

const canSubmitGoods = computed(() =>
  goodsItem.value !== null
    && goodsAgree.value
    && goodsMethodOptions.value.some(m => m.type === selectedMethod.value && m.available)
)

// The goods id travels as plan_id (like 创作会员), so the WeChat payment resume carries it too.
async function confirmGoods() {
  const g = goodsItem.value
  if (!g || !canSubmitGoods.value || submitting.value) return
  await createOrder(g.price, 'goods', g.id)
}

function leaveGoods() {
  const slug = goodsItem.value?.slug
  goodsItem.value = null
  router.push(slug ? `/goods/${slug}` : '/purchase')
}

async function loadGoodsFromQuery(): Promise<void> {
  const slug = typeof route.query.goods === 'string' ? route.query.goods.trim() : ''
  if (!slug) return
  try {
    goodsItem.value = await getGoods(slug)
    // Pick a CNY method when the default one is not.
    const usable = goodsMethodOptions.value.find(m => m.available)
    if (usable && !goodsMethodOptions.value.some(m => m.type === selectedMethod.value && m.available)) {
      selectedMethod.value = usable.type
    }
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('goods.notFound')))
  }
}

// --- 重置今日额度 checkout (/purchase?quota_reset=<groupId>) ---
const quotaResetQuote = ref<QuotaResetQuote | null>(null)
const quotaResetBalance = ref(0)
const quotaResetBalanceEnabled = ref(false)

const quotaResetFeeAmount = computed(() => {
  const price = quotaResetQuote.value?.price ?? 0
  if (feeRate.value <= 0 || price <= 0) return 0
  return ceilPaymentAmount((price * feeRate.value) / 100, DEFAULT_PAYMENT_CURRENCY)
})
const quotaResetTotalAmount = computed(() => roundPaymentAmount((quotaResetQuote.value?.price ?? 0) + quotaResetFeeAmount.value, DEFAULT_PAYMENT_CURRENCY))

const quotaResetMethodOptions = computed<PaymentMethodOption[]>(() =>
  enabledMethods.value.map((type) => {
    const ml = visibleMethods.value[type]
    return {
      type,
      display_name: ml?.display_name,
      fee_rate: ml?.fee_rate ?? 0,
      available: ml?.available !== false
        && normalizePaymentCurrency(ml?.currency) === DEFAULT_PAYMENT_CURRENCY
        && amountFitsMethod(quotaResetTotalAmount.value, type),
    }
  })
)

const canSubmitQuotaReset = computed(() =>
  quotaResetQuote.value?.can_buy === true
    && quotaResetMethodOptions.value.some(m => m.type === selectedMethod.value && m.available)
)

const quotaResetBalanceEnough = computed(() => {
  const q = quotaResetQuote.value
  // Same rule as the server: a shortfall under half a cent (invisible at 2 decimals) still pays.
  return !!q && q.balance_price > 0 && quotaResetBalance.value > 0 && q.balance_price - quotaResetBalance.value < 0.005
})

const quotaResetReasonText = computed(() => {
  const reason = quotaResetQuote.value?.reason
  return reason ? t(`quotaReset.reasons.${reason}`) : ''
})

function formatUsdLimit(v: number): string {
  return Number.isInteger(v) ? String(v) : v.toFixed(2)
}

// The group id travels as plan_id (like goods), so the WeChat payment resume carries it too.
async function confirmQuotaReset() {
  const q = quotaResetQuote.value
  if (!q || !canSubmitQuotaReset.value || submitting.value) return
  await createOrder(q.price, 'quota_reset', q.group_id)
}

async function payQuotaResetWithBalance() {
  const q = quotaResetQuote.value
  if (!q || !quotaResetBalanceEnough.value || submitting.value) return
  submitting.value = true
  try {
    const { data } = await paymentAPI.purchaseQuotaResetWithBalance(q.group_id)
    authStore.refreshUser()
    subscriptionStore.fetchActiveSubscriptions(true).catch(() => {})
    if (data.fulfillment_ok) {
      appStore.showSuccess(t('quotaReset.checkout.success'))
      quotaResetQuote.value = null
      router.push('/subscriptions')
    } else {
      appStore.showWarning(t('quotaReset.checkout.failed', { id: data.order_id }))
    }
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error')))
  } finally {
    submitting.value = false
  }
}

function leaveQuotaReset() {
  quotaResetQuote.value = null
  router.push('/subscriptions')
}

async function loadQuotaResetFromQuery(): Promise<void> {
  const raw = typeof route.query.quota_reset === 'string' ? route.query.quota_reset.trim() : ''
  const groupId = Number(raw)
  if (!raw || !Number.isInteger(groupId) || groupId <= 0) return
  try {
    const { data } = await paymentAPI.getQuotaResetQuotes()
    const quote = (data.items ?? []).find(q => q.group_id === groupId)
    if (!quote) {
      appStore.showError(t('quotaReset.checkout.notFound'))
      return
    }
    if (!data.enabled && quote.can_buy) quote.can_buy = false
    quotaResetQuote.value = quote
    quotaResetBalance.value = data.balance ?? 0
    quotaResetBalanceEnabled.value = data.balance_pay_enabled === true
    // Pick a CNY method when the default one is not.
    const usable = quotaResetMethodOptions.value.find(m => m.available)
    if (usable && !quotaResetMethodOptions.value.some(m => m.type === selectedMethod.value && m.available)) {
      selectedMethod.value = usable.type
    }
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('quotaReset.checkout.notFound')))
  }
}

// --- 创作会员 checkout (/purchase?tab=membership) ---
const membership = ref<CanvasMembershipStatus | null>(null)
const membershipPlan = ref<CanvasMembershipPlan | null>(null)
const membershipAgree = ref(false)

const membershipFeeAmount = computed(() => {
  const price = membershipPlan.value?.price ?? 0
  if (feeRate.value <= 0 || price <= 0) return 0
  return ceilPaymentAmount((price * feeRate.value) / 100, DEFAULT_PAYMENT_CURRENCY)
})
const membershipTotalAmount = computed(() => roundPaymentAmount((membershipPlan.value?.price ?? 0) + membershipFeeAmount.value, DEFAULT_PAYMENT_CURRENCY))

const membershipMethodOptions = computed<PaymentMethodOption[]>(() =>
  enabledMethods.value.map((type) => {
    const ml = visibleMethods.value[type]
    return {
      type,
      display_name: ml?.display_name,
      fee_rate: ml?.fee_rate ?? 0,
      available: ml?.available !== false
        && normalizePaymentCurrency(ml?.currency) === DEFAULT_PAYMENT_CURRENCY
        && amountFitsMethod(membershipTotalAmount.value, type),
    }
  })
)

const canSubmitMembership = computed(() =>
  membershipPlan.value !== null
    && membershipAgree.value
    && membershipMethodOptions.value.some(m => m.type === selectedMethod.value && m.available)
)

function formatDateOnly(value: string): string {
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? value : date.toLocaleDateString(localeCode.value)
}

async function confirmMembership() {
  const plan = membershipPlan.value
  if (!plan || !canSubmitMembership.value || submitting.value) return
  await createOrder(plan.price, 'membership', plan.id, { membershipTerms: true })
}

function leaveMembership() {
  membership.value = null
  router.push('/purchase')
}

// Opens the 创作会员 checkout for ?tab=membership, and for a WeChat payment resuming a membership order.
async function loadMembershipFromQuery(): Promise<void> {
  if (route.query.tab !== 'membership' && route.query.order_type !== 'membership') return
  try {
    const status = await getCanvasMembership()
    membership.value = status
    const wanted = Number(route.query.plan_id)
    membershipPlan.value = status.plans.find(p => p.id === wanted) ?? status.plans[0] ?? null
    const usable = membershipMethodOptions.value.find(m => m.available)
    if (usable && !membershipMethodOptions.value.some(m => m.type === selectedMethod.value && m.available)) {
      selectedMethod.value = usable.type
    }
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error')))
  }
}

// --- Pay with balance ---
const showBalanceConfirm = ref(false)
const balanceCost = computed(() => selectedPlan.value?.balance_price ?? 0)
const currentBalance = computed(() => user.value?.balance ?? 0)
const balanceGap = computed(() => Math.max(0, Math.round((balanceCost.value - currentBalance.value) * 100) / 100))
const balancePayAvailable = computed(() => checkout.value.balance_subscription_enabled === true && balanceCost.value > 0)

// After education verification, plan prices change; refresh them without resetting the page.
async function reloadCheckoutPrices() {
  try {
    const res = await paymentAPI.getCheckoutInfo()
    checkout.value = res.data
  } catch {
    // keep current prices; the order itself is always priced by the backend
  }
}

function goTopUp() {
  selectedPlan.value = null
  activeTab.value = 'recharge'
}

async function confirmBalancePurchase() {
  showBalanceConfirm.value = false
  const plan = selectedPlan.value
  if (!plan || submitting.value) return
  submitting.value = true
  try {
    const { data } = await paymentAPI.purchaseSubscriptionWithBalance(plan.id)
    if (data.fulfillment_ok) {
      appStore.showSuccess(t('payment.balancePay.success'))
    } else {
      appStore.showWarning(t('payment.balancePay.fulfillmentPending', { orderId: data.order_id }))
    }
    selectedPlan.value = null
    authStore.refreshUser()
    subscriptionStore.fetchActiveSubscriptions(true).catch(() => {})
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error')))
  } finally {
    submitting.value = false
  }
}

function selectPlan(plan: SubscriptionPlan) {
  selectedPlan.value = plan
  errorMessage.value = ''
}

function selectPlanFromModal(plan: SubscriptionPlan) {
  showRenewalModal.value = false
  renewGroupId.value = null
  selectedPlan.value = plan
  errorMessage.value = ''
}

function closeRenewalModal() {
  showRenewalModal.value = false
  renewGroupId.value = null
}

async function handleSubmitRecharge() {
  if (!canSubmit.value || submitting.value) return
  await createOrder(validAmount.value, 'balance')
}

async function confirmSubscribe() {
  if (!selectedPlan.value || submitting.value) return
  await createOrder(selectedPlan.value.price, 'subscription', selectedPlan.value.id)
}

async function createOrder(orderAmount: number, orderType: OrderType, planId?: number, options: CreateOrderOptions = {}) {
  track('checkout_start', { type: orderType, amount: orderAmount, ...(planId ? { plan: planId } : {}) })
  submitting.value = true
  errorMessage.value = ''
  errorHintMessage.value = ''
  const requestType = normalizeVisibleMethod(options.paymentType || selectedMethod.value) || options.paymentType || selectedMethod.value
  try {
    const payload = buildCreateOrderPayload({
      amount: orderAmount,
      paymentType: requestType,
      orderType,
      planId,
      courseId: options.courseId,
      membershipTerms: options.membershipTerms,
      origin: typeof window !== 'undefined' ? window.location.origin : '',
      isMobile: isMobileDevice(),
      isWechatBrowser: typeof window !== 'undefined' && /MicroMessenger/i.test(window.navigator.userAgent),
      forceQRCode: !!(checkout.value.alipay_force_qrcode && normalizeVisibleMethod(requestType) === 'alipay'),
      mobilePrecreateDeepLink: checkout.value.alipay_mobile_precreate_deep_link === true,
    })
    if (options.openid) {
      payload.openid = options.openid
    }
    if (options.wechatResumeToken) {
      payload.wechat_resume_token = options.wechatResumeToken
    }

    const result = await paymentStore.createOrder(payload) as CreateOrderResult & { resume_token?: string }
    const openWindow = (url: string) => {
      const win = window.open(url, 'paymentPopup', getPaymentPopupFeatures())
      if (!win || win.closed) {
        window.location.href = url
      }
    }
    const visibleMethod = normalizeVisibleMethod(requestType) || requestType
    // When user clicks the dedicated Stripe button, leave method blank so the
    // landing page renders Stripe's full Payment Element (card/link/alipay/wxpay).
    const stripeMethod = visibleMethod === 'stripe'
      ? ''
      : visibleMethod === 'wxpay' ? 'wechat_pay' : 'alipay'
    const stripeRouteUrl = result.client_secret && visibleMethod !== 'airwallex'
      ? router.resolve({
        path: '/payment/stripe',
        query: {
          order_id: String(result.order_id),
          client_secret: result.client_secret,
          method: stripeMethod || undefined,
          resume_token: result.resume_token || undefined,
        },
      }).href
      : ''
    const airwallexRouteUrl = result.client_secret && result.intent_id
      ? router.resolve({
        path: '/payment/airwallex',
        query: {
          order_id: String(result.order_id),
          out_trade_no: result.out_trade_no || undefined,
          resume_token: result.resume_token || undefined,
        },
      }).href
      : ''
    const decision = decidePaymentLaunch(result, {
      visibleMethod,
      orderType,
      isMobile: isMobileDevice(),
      isWechatBrowser: typeof window !== 'undefined' && /MicroMessenger/i.test(window.navigator.userAgent),
      forceQRCode: !!(checkout.value.alipay_force_qrcode && visibleMethod === 'alipay'),
      mobilePrecreateDeepLink: checkout.value.alipay_mobile_precreate_deep_link === true,
      stripePopupUrl: stripeRouteUrl,
      stripeRouteUrl,
      airwallexRouteUrl,
    })

    if (decision.kind === 'wechat_oauth' && decision.oauth?.authorize_url) {
      window.location.href = buildWechatOAuthAuthorizeUrl(decision.oauth.authorize_url, {
        paymentType: visibleMethod,
        orderType,
        planId,
        courseId: options.courseId,
        orderAmount,
      })
      return
    }

    if (decision.kind === 'unhandled') {
      applyScenarioError({ reason: 'UNHANDLED_PAYMENT_SCENARIO' }, visibleMethod)
      return
    }

    paymentState.value = decision.paymentState
    paymentPhase.value = 'paying'
    persistRecoverySnapshot(decision.recovery)

    if (decision.kind === 'stripe_popup') {
      openWindow(decision.paymentState.payUrl)
      return
    }
    if (decision.kind === 'stripe_route') {
      window.location.href = decision.paymentState.payUrl
      return
    }
    if (decision.kind === 'airwallex_route') {
      window.location.href = decision.paymentState.payUrl
      return
    }
    if (decision.kind === 'wechat_jsapi' && decision.jsapi) {
      try {
        const jsapiResult = await invokeWechatJsapiPayment(decision.jsapi as Record<string, unknown>)
        const errMsg = String(jsapiResult.err_msg || '').toLowerCase()
        if (errMsg.includes('cancel')) {
          appStore.showInfo(t('payment.qr.cancelled'))
          resetPayment()
        } else if (errMsg && !errMsg.includes('ok')) {
          resetPayment()
          const fallbackApplied = await attemptMobileQrFallback(
            { reason: 'WECHAT_JSAPI_FAILED', message: errMsg },
            {
              orderAmount,
              orderType,
              planId,
              courseId: options.courseId,
              paymentType: visibleMethod,
              attempted: options.mobileQrFallbackAttempted === true,
            },
          )
          if (!fallbackApplied) {
            applyScenarioError({ reason: 'WECHAT_JSAPI_FAILED', message: errMsg }, visibleMethod)
          }
        } else {
          const resultState = { ...decision.paymentState }
          resetPayment()
          await redirectToPaymentResult(resultState)
        }
      } catch (err: unknown) {
        resetPayment()
        const fallbackApplied = await attemptMobileQrFallback(err, {
          orderAmount,
          orderType,
          planId,
          courseId: options.courseId,
          paymentType: visibleMethod,
          attempted: options.mobileQrFallbackAttempted === true,
        })
        if (!fallbackApplied) {
          throw err
        }
      }
      return
    }
    if (decision.kind === 'redirect_waiting' && decision.paymentState.payUrl) {
      if (isMobileDevice()) {
        window.location.href = decision.paymentState.payUrl
        return
      }
      openWindow(decision.paymentState.payUrl)
    }
  } catch (err: unknown) {
    const apiErr = err as Record<string, unknown>
    if (apiErr.reason === 'TOO_MANY_PENDING') {
      const metadata = apiErr.metadata as Record<string, unknown> | undefined
      errorMessage.value = t('payment.errors.tooManyPending', { max: metadata?.max || '' })
      errorHintMessage.value = ''
    } else if (apiErr.reason === 'CANCEL_RATE_LIMITED') {
      errorMessage.value = t('payment.errors.cancelRateLimited')
      errorHintMessage.value = ''
    } else if (await attemptMobileQrFallback(err, {
      orderAmount,
      orderType,
      planId,
      courseId: options.courseId,
      paymentType: requestType,
      attempted: options.mobileQrFallbackAttempted === true,
    })) {
      return
    } else {
      const handled = applyScenarioError(
        err,
        normalizeVisibleMethod(options.paymentType || selectedMethod.value) || selectedMethod.value,
      )
      if (!handled) {
        errorMessage.value = extractI18nErrorMessage(err, t, 'payment.errors', extractApiErrorMessage(err, t('payment.result.failed')))
        errorHintMessage.value = ''
      }
      if (handled) {
        return
      }
    }
    appStore.showError(buildPaymentErrorToastMessage(errorMessage.value, errorHintMessage.value))
  } finally {
    submitting.value = false
  }
}

interface MobileQrFallbackContext {
  orderAmount: number
  orderType: OrderType
  planId?: number
  courseId?: number
  paymentType: string
  attempted: boolean
}

function shouldFallbackToDesktopQr(err: unknown, paymentMethod: string, attempted: boolean): boolean {
  if (attempted || !isMobileDevice()) {
    return false
  }

  const normalizedMethod = normalizeVisibleMethod(paymentMethod) || paymentMethod
  const reason = typeof err === 'object' && err && 'reason' in err && typeof err.reason === 'string'
    ? err.reason
    : ''
  const message = err instanceof Error
    ? err.message
    : (typeof err === 'object' && err && 'message' in err && typeof err.message === 'string'
      ? err.message
      : '')
  const normalizedMessage = message.toLowerCase()

  if (normalizedMethod === 'wxpay') {
    return reason === 'WECHAT_H5_NOT_AUTHORIZED'
      || reason === 'WECHAT_PAYMENT_MP_NOT_CONFIGURED'
      || reason === 'WECHAT_JSAPI_FAILED'
      || reason === 'PAYMENT_GATEWAY_ERROR'
      || reason === 'UNHANDLED_PAYMENT_SCENARIO'
      || normalizedMessage.includes('weixinjsbridge is unavailable')
      || normalizedMessage.includes('wechat_jsapi_unavailable')
  }

  if (normalizedMethod === 'alipay') {
    return reason === 'PAYMENT_GATEWAY_ERROR' || reason === 'UNHANDLED_PAYMENT_SCENARIO'
  }

  return false
}

async function attemptMobileQrFallback(err: unknown, context: MobileQrFallbackContext): Promise<boolean> {
  if (!shouldFallbackToDesktopQr(err, context.paymentType, context.attempted)) {
    return false
  }

  try {
    const visibleMethod = normalizeVisibleMethod(context.paymentType) || context.paymentType
    const payload = buildCreateOrderPayload({
      amount: context.orderAmount,
      paymentType: visibleMethod,
      orderType: context.orderType,
      planId: context.planId,
      courseId: context.courseId,
      origin: typeof window !== 'undefined' ? window.location.origin : '',
      isMobile: false,
      isWechatBrowser: false,
    })
    const result = await paymentStore.createOrder(payload) as CreateOrderResult & { resume_token?: string }
    const stripeMethod = visibleMethod === 'wxpay' ? 'wechat_pay' : 'alipay'
    const stripeRouteUrl = result.client_secret
      ? router.resolve({
        path: '/payment/stripe',
        query: {
          order_id: String(result.order_id),
          client_secret: result.client_secret,
          method: stripeMethod,
          resume_token: result.resume_token || undefined,
        },
      }).href
      : ''
    const decision = decidePaymentLaunch(result, {
      visibleMethod,
      orderType: context.orderType,
      isMobile: false,
      isWechatBrowser: false,
      stripePopupUrl: stripeRouteUrl,
      stripeRouteUrl,
    })

    if (decision.kind !== 'qr_waiting' || !decision.paymentState.qrCode) {
      return false
    }

    errorMessage.value = ''
    errorHintMessage.value = ''
    paymentState.value = decision.paymentState
    paymentPhase.value = 'paying'
    persistRecoverySnapshot(decision.recovery)
    appStore.showWarning(t('payment.errors.mobilePaymentFallbackToQr'))
    return true
  } catch {
    return false
  }
}

function applyScenarioError(err: unknown, paymentMethod: string): boolean {
  const descriptor = describePaymentScenarioError(err, {
    paymentMethod,
    isMobile: isMobileDevice(),
    isWechatBrowser: typeof window !== 'undefined' && /MicroMessenger/i.test(window.navigator.userAgent),
  })
  if (!descriptor) {
    errorMessage.value = ''
    errorHintMessage.value = ''
    return false
  }
  errorMessage.value = t(descriptor.messageKey)
  errorHintMessage.value = descriptor.hintKey ? t(descriptor.hintKey) : ''
  appStore.showError(buildPaymentErrorToastMessage(errorMessage.value, errorHintMessage.value))
  return true
}

async function resumeWechatPaymentFromQuery() {
  const resume = parseWechatResumeRoute(route.query, checkout.value.plans, validAmount.value)
  if (!resume) {
    return
  }

  selectedMethod.value = resume.paymentType
  if (resume.orderType === 'balance' && resume.orderAmount > 0) {
    amount.value = resume.orderAmount
  }
  if (resume.orderType === 'subscription' && resume.planId) {
    selectedPlan.value = checkout.value.plans.find(plan => plan.id === resume.planId) ?? null
  }

  await router.replace({ path: route.path, query: stripWechatResumeQuery(route.query) })

  const courseId = resume.orderType === 'course' ? resume.courseId ?? course.value?.id : undefined

  if (resume.wechatResumeToken) {
    await createOrder(0, resume.orderType, resume.planId, {
      courseId,
      wechatResumeToken: resume.wechatResumeToken,
      paymentType: resume.paymentType,
      isResume: true,
    })
    return
  }

  if (resume.orderAmount > 0 && resume.openid) {
    await createOrder(resume.orderAmount, resume.orderType, resume.planId, {
      courseId,
      openid: resume.openid,
      paymentType: resume.paymentType,
      isResume: true,
    })
  }
}

// 老用户锁价 rule shown above the plans (null when the program is off).
const priceLockGraceDays = ref<number | null>(null)

// 首充奖励: shown while the user hasn't paid for a top-up yet and the program is on.
const firstTopupRule = ref<{ percent: number; cap: number; min: number } | null>(null)
const firstTopup = computed(() => (checkout.value.first_topup_eligible ? firstTopupRule.value : null))
const firstTopupTerms = computed(() => {
  const r = firstTopup.value
  if (!r) return ''
  const parts: string[] = []
  if (r.min > 0) parts.push(t('payment.firstTopup.min', { min: r.min }))
  if (r.cap > 0) parts.push(t('payment.firstTopup.cap', { cap: r.cap }))
  parts.push(t('payment.firstTopup.once'))
  return parts.join('，')
})
const firstTopupBonus = computed(() => {
  const r = firstTopup.value
  const credited = creditedAmount.value
  if (!r || credited <= 0 || credited < r.min) return 0
  const bonus = Math.round(credited * r.percent) / 100
  return r.cap > 0 ? Math.min(bonus, r.cap) : bonus
})

onMounted(async () => {
  track('pricing_view')
  growthAPI.getPublicConfig().then((cfg) => {
    priceLockGraceDays.value = cfg.price_lock_enabled ? cfg.price_lock_grace_days : null
    if ((cfg.first_topup_bonus_percent ?? 0) > 0) {
      firstTopupRule.value = {
        percent: cfg.first_topup_bonus_percent ?? 0,
        cap: cfg.first_topup_bonus_cap ?? 0,
        min: cfg.first_topup_min_amount ?? 0
      }
    }
  }).catch(() => {})
  try {
    const res = await paymentAPI.getCheckoutInfo()
    checkout.value = res.data
    if (enabledMethods.value.length) {
      const order: readonly string[] = METHOD_ORDER
      const sorted = [...enabledMethods.value].sort((a, b) => {
        const ai = order.indexOf(a)
        const bi = order.indexOf(b)
        return (ai === -1 ? 999 : ai) - (bi === -1 ? 999 : bi)
      })
      selectedMethod.value = sorted[0]
    }
    if (typeof window !== 'undefined') {
      if (hasWechatResumeQuery(route.query)) {
        removeRecoverySnapshot()
      }
      const routeResumeToken = typeof route.query.resume_token === 'string'
        ? route.query.resume_token
        : typeof route.query.wechat_resume_token === 'string'
          ? route.query.wechat_resume_token
          : undefined
      const restored = readPaymentRecoverySnapshot(
        window.localStorage.getItem(PAYMENT_RECOVERY_STORAGE_KEY),
        { resumeToken: routeResumeToken },
      )
      if (restored) {
        paymentState.value = restored
        paymentPhase.value = 'paying'
        const restoredMethod = normalizeVisibleMethod(restored.paymentType)
          || (visibleMethods.value[restored.paymentType] ? restored.paymentType : '')
        if (restoredMethod) {
          selectedMethod.value = restoredMethod
        }
      } else {
        removeRecoverySnapshot()
      }
    }
    await loadCourseFromQuery()
    await loadMembershipFromQuery()
    await loadGoodsFromQuery()
    await loadQuotaResetFromQuery()
    await resumeWechatPaymentFromQuery()
    if (checkout.value.balance_disabled) {
      activeTab.value = 'subscription'
    }
    // Handle renewal navigation: ?tab=subscription&group=123
    if (route.query.tab === 'subscription') {
      activeTab.value = 'subscription'
      // From the home page / pricing: ?tab=subscription&plan=<id> opens that plan.
      const wantedPlan = checkout.value.plans.find((p) => p.id === Number(route.query.plan))
      if (wantedPlan) {
        selectedPlan.value = wantedPlan
      } else if (route.query.group) {
        const groupId = Number(route.query.group)
        const groupPlans = checkout.value.plans.filter(p => p.group_id === groupId)
        if (groupPlans.length === 1) {
          selectedPlan.value = groupPlans[0]
        } else if (groupPlans.length > 1) {
          renewGroupId.value = groupId
          showRenewalModal.value = true
        }
      }
    }
  } catch (err: unknown) { appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error'))) }
  finally { loading.value = false }
  // Fetch active subscriptions (uses cache, non-blocking)
  subscriptionStore.fetchActiveSubscriptions().catch(() => {})
})
</script>
