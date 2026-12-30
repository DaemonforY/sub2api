import type { ApiKey } from '@/types'
import type { SubscriptionPlan } from '@/types/payment'
import { platformLabel } from '@/utils/platformColors'

// The names our groups go by, rather than the companies'.
const PLATFORM_NAMES: Record<string, string> = { anthropic: 'Claude', openai: 'GPT' }

/**
 * reuse: the setup they have keeps working. setup: nothing is connected yet, or (with platform)
 * their keys belong to other platforms.
 */
export type AfterPurchaseAdvice = { kind: 'reuse' } | { kind: 'setup'; platform?: string }

/**
 * What a buyer has to do with their API keys, or null when we can't tell. Mirrors
 * BillingRouteService: with smart billing any key of the plan's platform draws on the
 * subscription; without it only a key in the plan's own group does.
 */
export function afterPurchaseAdvice(input: {
  orderType: string
  plan?: Pick<SubscriptionPlan, 'group_id' | 'group_platform'>
  keys: Pick<ApiKey, 'group_id' | 'group' | 'status' | 'last_used_at'>[]
  smartBilling: boolean
}): AfterPurchaseAdvice | null {
  const keys = input.keys.filter((k) => k.status === 'active' && k.group_id)
  if (input.orderType === 'balance') {
    // A subscription key only falls back to balance with smart billing.
    const usable = keys.filter((k) => input.smartBilling || k.group?.subscription_type !== 'subscription')
    return usable.some((k) => k.last_used_at) ? { kind: 'reuse' } : { kind: 'setup' }
  }
  if (input.orderType !== 'subscription' || !input.plan?.group_platform) return null
  const { group_id: groupId, group_platform: platform } = input.plan
  const usable = keys.filter((k) => k.group_id === groupId || (input.smartBilling && k.group?.platform === platform))
  if (usable.some((k) => k.last_used_at)) return { kind: 'reuse' }
  return keys.length && !usable.length ? { kind: 'setup', platform: PLATFORM_NAMES[platform] || platformLabel(platform) } : { kind: 'setup' }
}
