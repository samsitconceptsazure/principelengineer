import {describe,it,expect,vi,afterEach} from 'vitest'
import {inr,read,updateStock,APIError} from './api'
afterEach(()=>vi.unstubAllGlobals())
describe('container lab API client',()=>{
 it('converts minor currency',()=>expect(inr(14900)).toContain('149.00'))
 it('loads actual release data',async()=>{const f=vi.fn(async()=>new Response('{"version":"1.0.0"}'));vi.stubGlobal('fetch',f);expect(await read('/api/v1/build','token')).toEqual({version:'1.0.0'})})
 it('sends optimistic revision and bearer',async()=>{const f=vi.fn((path:string,opts:RequestInit)=>Promise.resolve(new Response('{"stock":101,"version":2}')));vi.stubGlobal('fetch',f);await updateStock('QA-PERSIST',101,1,'token');expect(f.mock.calls[0][1].method).toBe('PATCH');expect(JSON.parse(f.mock.calls[0][1].body as string)).toEqual({stock:101,expected_version:1});expect(f.mock.calls[0][1].headers).toMatchObject({Authorization:'Bearer token'})})
 it('handles conflict',async()=>{vi.stubGlobal('fetch',vi.fn(async()=>new Response('{"error":"version conflict"}',{status:409})));await expect(updateStock('QA-PERSIST',101,1,'token')).rejects.toMatchObject({status:409})})
 it('handles unavailable service',async()=>{vi.stubGlobal('fetch',vi.fn(async()=>new Response('{}',{status:503})));await expect(read('/api/v1/catalog','token')).rejects.toBeInstanceOf(APIError)})
})
