import{describe,it,expect,vi,afterEach}from'vitest';import{api,APIError,money,validIntent}from'./api';
afterEach(()=>vi.unstubAllGlobals());
describe('REST client',()=>{
 it('formats minor units',()=>expect(money('250')).toBe('₹2.50'));
 it('validates intent',()=>{expect(validIntent({order_key:'test-0001',sku:'QA-RACE',quantity:1})).toBe(true);expect(validIntent({order_key:'tiny',sku:'QA-RACE',quantity:1})).toBe(false);expect(validIntent({order_key:'test-0001',sku:'QA-RACE',quantity:0})).toBe(false)});
 it('authenticates reads',async()=>{const f=vi.fn().mockResolvedValue(new Response('{"items":[]}'));vi.stubGlobal('fetch',f);expect(await api('/products','abc')).toEqual({items:[]});expect(f.mock.calls[0][1].headers.Authorization).toBe('Bearer abc')});
 it('preserves stable key on post',async()=>{const f=vi.fn().mockResolvedValue(new Response('{"status":"completed"}'));vi.stubGlobal('fetch',f);const intent={order_key:'test-0001',sku:'QA-RACE',quantity:2};await api('/orders','abc',intent);expect(JSON.parse(f.mock.calls[0][1].body)).toEqual(intent)});
 it('reports response errors and correlation',async()=>{vi.stubGlobal('fetch',vi.fn().mockResolvedValue(new Response('{"error":"unavailable"}',{status:503,headers:{'X-Request-ID':'correlation'}})));await expect(api('/orders','abc')).rejects.toMatchObject({status:503,requestId:'correlation',message:'unavailable'})});
});
