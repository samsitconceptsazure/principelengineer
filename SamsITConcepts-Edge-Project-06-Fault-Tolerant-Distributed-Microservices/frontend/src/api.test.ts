import{describe,it,expect,vi,afterEach}from'vitest';import{api,money,stock,validQuote}from'./api'
afterEach(()=>vi.unstubAllGlobals())
describe('resilience client',()=>{
 it('formats values and preserves unknown',()=>{expect(money(250)).toBe('₹2.50');expect(money(null)).toBe('—');expect(stock(null)).toBe('Unknown');expect(stock(0)).toBe('0')})
 it('validates quote',()=>{expect(validQuote('QA-LOAD',2)).toBe(true);expect(validQuote('bad sku',1)).toBe(false);expect(validQuote('QA-LOAD',0)).toBe(false)})
 it('accepts expected degraded 503 without treating quote as successful',async()=>{vi.stubGlobal('fetch',vi.fn().mockResolvedValue(new Response('{"eligible":false,"total_minor":null}',{status:503})));const r=await api('/quote','token',{sku:'QA-LOAD',quantity:1},{allow:[503]});expect(r.status).toBe(503);expect(r.data).toEqual({eligible:false,total_minor:null})})
 it('uses distinct lab auth headers',async()=>{const f=vi.fn().mockResolvedValue(new Response('{"mode":"normal"}'));vi.stubGlobal('fetch',f);await api('/lab/fault/inventory','api',{mode:'normal'},{lab:'lab'});expect(f.mock.calls[0][1].headers).toMatchObject({Authorization:'Bearer api','X-Lab-Token':'lab'})})
 it('reports unexpected errors and correlation',async()=>{vi.stubGlobal('fetch',vi.fn().mockResolvedValue(new Response('{"error":"forbidden"}',{status:403,headers:{'X-Request-ID':'rid'}})));await expect(api('/catalog','bad')).rejects.toMatchObject({code:403,requestID:'rid'})})
})
