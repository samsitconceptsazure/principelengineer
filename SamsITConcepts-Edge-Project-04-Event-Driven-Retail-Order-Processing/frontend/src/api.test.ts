import{describe,it,expect,vi,afterEach}from'vitest';import{api,money,validIntent,short}from'./api';
afterEach(()=>vi.unstubAllGlobals());
describe('event console client',()=>{
 it('formats integer paise',()=>expect(money(250)).toBe('₹2.50'));
 it('validates stable intent',()=>{expect(validIntent({order_key:'test-0001',sku:'QA-RACE',quantity:1})).toBe(true);expect(validIntent({order_key:'tiny',sku:'QA-RACE',quantity:1})).toBe(false);expect(validIntent({order_key:'test-0001',sku:'QA-RACE',quantity:0})).toBe(false)});
 it('authenticates reads',async()=>{const f=vi.fn().mockResolvedValue(new Response('[]'));vi.stubGlobal('fetch',f);expect(await api('/products','abc')).toEqual([]);expect(f.mock.calls[0][1].headers.Authorization).toBe('Bearer abc')});
 it('treats 202 as accepted and preserves key',async()=>{const f=vi.fn().mockResolvedValue(new Response('{"status":"queued"}',{status:202}));vi.stubGlobal('fetch',f);const i={order_key:'test-0001',sku:'QA-RACE',quantity:2};expect(await api('/orders','abc',i)).toEqual({status:'queued'});expect(JSON.parse(f.mock.calls[0][1].body)).toEqual(i)});
 it('reports conflict and correlation',async()=>{vi.stubGlobal('fetch',vi.fn().mockResolvedValue(new Response('{"error":"mismatch"}',{status:409,headers:{'X-Request-ID':'correlation'}})));await expect(api('/orders','abc')).rejects.toMatchObject({status:409,requestId:'correlation',message:'mismatch'})});
 it('abbreviates long event IDs',()=>expect(short('123456789012345678')).toBe('123456789012…'));
})
