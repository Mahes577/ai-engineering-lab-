import type { Config } from "tailwindcss";
const config:Config={content:["./app/**/*.{ts,tsx}","./components/**/*.{ts,tsx}"],theme:{extend:{colors:{ink:"#101828",accent:"#B9F227"},boxShadow:{soft:"0 12px 40px rgba(16,24,40,.08)"}}},plugins:[]};export default config;
