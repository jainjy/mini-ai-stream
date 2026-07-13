import Header from "../components/Header/Header";

export default function MainLayout({ children }) {
  return (
    <div className="h-screen flex flex-col bg-white dark:bg-gray-900">
      <Header />
      <main className="flex-1 flex overflow-hidden">{children}</main>
    </div>
  );
}
