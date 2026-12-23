import{describe,it,expect,vi,afterEach}from'vitest';import{api,money,valid,terminal,label}from'./api'
afterEach(()=>vi.unstubAllGlobals())
describe('saga UI client',()=>{
 it('formats INR paise',()=>expect(money(450)).toBe('₹4.50'))
 it('validates stable key and bounded quantity',()=>{expect(valid({order_key:'test-0001',sku:'QA-SAGA',quantity:1,scenario:'normal'})).toBe(true);expect(valid({order_key:'short',sku:'QA-SAGA',quantity:1,scenario:'normal'})).toBe(false);expect(valid({order_key:'test-0001',sku:'QA-SAGA',quantity:0,scenario:'normal'})).toBe(false)})
 it('recognizes terminal compensation',()=>{expect(terminal('compensated')).toBe(true);expect(terminal('refund_pending')).toBe(false);expect(label('charge_pending')).toBe('charge pending')})
 it('preserves payload and accepts queued response',async()=>{const f=vi.fn().mockResolvedValue(new Response('{"state":"reserve_pending"}',{status:202}));vi.stubGlobal('fetch',f);const i={order_key:'test-0001',sku:'QA-SAGA',quantity:1,scenario:'payment_decline'};expect(await api('/orders','abc',i)).toEqual({state:'reserve_pending'});expect(JSON.parse(f.mock.calls[0][1].body)).toEqual(i);expect(f.mock.calls[0][1].headers.Authorization).toBe('Bearer abc')})
 it('reports conflicts and correlation',async()=>{vi.stubGlobal('fetch',vi.fn().mockResolvedValue(new Response('{"error":"conflict"}',{status:409,headers:{'X-Request-ID':'rid'}})));await expect(api('/orders','abc',{})).rejects.toMatchObject({status:409,requestId:'rid'})})
})
