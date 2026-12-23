import {describe,it,expect,vi,afterEach} from 'vitest'
import {catalog,read,ms,inr} from './api'
afterEach(()=>vi.unstubAllGlobals())
describe('network console API',()=>{
 it('marks unreached probe',()=>expect(ms(-1)).toBe('Not reached'))
 it('formats price',()=>expect(inr(14900)).toContain('149.00'))
 it('reads live data and token',async()=>{const f=vi.fn((p:string,o:RequestInit)=>Promise.resolve(new Response('{"items":[],"served_by":"catalog-a","attempts":[]}')));vi.stubGlobal('fetch',f);expect((await catalog('token')).served_by).toBe('catalog-a');expect(f.mock.calls[0][1].headers).toMatchObject({Authorization:'Bearer token'})})
 it('preserves failure details from gateway 503',async()=>{vi.stubGlobal('fetch',vi.fn(async()=>new Response('{"items":[],"served_by":"","attempts":[],"error":"no replica"}',{status:503})));expect((await catalog('token')).error).toBe('no replica')})
 it('rejects unauthorized requests',async()=>{vi.stubGlobal('fetch',vi.fn(async()=>new Response('{}',{status:401})));await expect(read('/api/v1/network','bad')).rejects.toThrow('HTTP 401')})
})
