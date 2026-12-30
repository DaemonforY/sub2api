import { describe, expect, it } from 'vitest'
import { afterPurchaseAdvice } from '@/utils/afterPurchase'
import type { ApiKey } from '@/types'

const key = (group_id: number, platform: string, used = true, subscription_type = 'standard', status = 'active') =>
  ({ group_id, status, last_used_at: used ? '2026-12-29T00:00:00Z' : null, group: { platform, subscription_type } }) as unknown as ApiKey
const plan = { group_id: 2, group_platform: 'openai' }

describe('afterPurchaseAdvice', () => {
  it('keeps the current setup when a used key covers the purchase', () => {
    expect(afterPurchaseAdvice({ orderType: 'subscription', plan, keys: [key(1, 'openai')], smartBilling: true })).toEqual({ kind: 'reuse' })
    expect(afterPurchaseAdvice({ orderType: 'balance', keys: [key(2, 'openai', true, 'subscription')], smartBilling: true })).toEqual({ kind: 'reuse' })
  })

  it('without smart billing only a key in the plan group counts', () => {
    expect(afterPurchaseAdvice({ orderType: 'subscription', plan, keys: [key(1, 'openai')], smartBilling: false })?.kind).toBe('setup')
    expect(afterPurchaseAdvice({ orderType: 'subscription', plan, keys: [key(2, 'openai')], smartBilling: false })).toEqual({ kind: 'reuse' })
    expect(afterPurchaseAdvice({ orderType: 'balance', keys: [key(2, 'openai', true, 'subscription')], smartBilling: false })).toEqual({ kind: 'setup' })
  })

  it('asks for a key when the plan is for another platform', () => {
    const advice = afterPurchaseAdvice({ orderType: 'subscription', plan: { group_id: 9, group_platform: 'anthropic' }, keys: [key(1, 'openai')], smartBilling: true })
    expect(advice).toEqual({ kind: 'setup', platform: 'Claude' })
  })

  it('sends people who never connected anything to the setup steps', () => {
    expect(afterPurchaseAdvice({ orderType: 'balance', keys: [key(1, 'openai', false)], smartBilling: true })).toEqual({ kind: 'setup' })
    expect(afterPurchaseAdvice({ orderType: 'subscription', plan, keys: [], smartBilling: true })).toEqual({ kind: 'setup' })
    expect(afterPurchaseAdvice({ orderType: 'balance', keys: [key(1, 'openai', true, 'standard', 'expired')], smartBilling: true })).toEqual({ kind: 'setup' })
  })

  it('says nothing when it cannot tell', () => {
    expect(afterPurchaseAdvice({ orderType: 'subscription', keys: [key(1, 'openai')], smartBilling: true })).toBeNull()
    expect(afterPurchaseAdvice({ orderType: 'course', keys: [], smartBilling: true })).toBeNull()
  })
})
