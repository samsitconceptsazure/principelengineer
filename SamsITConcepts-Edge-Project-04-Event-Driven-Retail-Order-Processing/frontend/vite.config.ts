import {defineConfig} from 'vite';
import react from '@vitejs/plugin-react';
export default defineConfig({plugins:[react()],server:{port:5176,strictPort:true,proxy:{'/api':'http://127.0.0.1:8084','/healthz':'http://127.0.0.1:8084','/readyz':'http://127.0.0.1:8084'}}});
