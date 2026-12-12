import type {Metadata} from "next";import "./globals.css";
export const metadata:Metadata={title:"AI Engineering Lab",description:"A unified environment to learn, experiment, build projects, and measure engineering progress."};
export default function RootLayout({children}:{children:React.ReactNode}){return <html lang="en"><body>{children}</body></html>}
