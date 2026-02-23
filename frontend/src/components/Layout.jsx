import { Link, useLocation } from 'react-router-dom'
import { HiOutlineHome, HiOutlineDocumentAdd, HiOutlineIdentification } from 'react-icons/hi'

function Layout({ children }) {
    const location = useLocation()

    const navLinks = [
        { to: '/', label: 'Generator', icon: HiOutlineDocumentAdd },
    ]

    return (
        <div className="min-h-screen bg-gradient-to-br from-slate-50 via-white to-primary-50/30">
            {/* Header */}
            <header className="sticky top-0 z-50 bg-white/80 backdrop-blur-xl border-b border-gray-200/50 shadow-sm">
                <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
                    <div className="flex items-center justify-between h-16">
                        {/* Logo */}
                        <Link to="/" className="flex items-center gap-3 group">
                            <div className="w-10 h-10 bg-gradient-to-br from-primary-500 to-primary-700 rounded-xl flex items-center justify-center shadow-lg shadow-primary-500/25 group-hover:shadow-primary-500/40 transition-shadow duration-300">
                                <HiOutlineIdentification className="w-6 h-6 text-white" />
                            </div>
                            <div>
                                <h1 className="text-lg font-bold text-gray-900 tracking-tight">Biodata OCR</h1>
                                <p className="text-[10px] font-medium text-gray-400 -mt-0.5 tracking-wider uppercase">Manajemen Biodata</p>
                            </div>
                        </Link>

                        {/* Navigation */}
                        <nav className="flex items-center gap-1">
                            {navLinks.map(({ to, label, icon: Icon }) => {
                                const isActive = location.pathname === to
                                return (
                                    <Link
                                        key={to}
                                        to={to}
                                        className={`flex items-center gap-2 px-4 py-2 rounded-xl text-sm font-medium transition-all duration-200 ${isActive
                                            ? 'bg-primary-50 text-primary-700 shadow-sm'
                                            : 'text-gray-500 hover:text-gray-700 hover:bg-gray-100'
                                            }`}
                                    >
                                        <Icon className="w-5 h-5" />
                                        <span className="hidden sm:inline">{label}</span>
                                    </Link>
                                )
                            })}
                        </nav>
                    </div>
                </div>
            </header>

            {/* Main Content */}
            <main className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
                {children}
            </main>

            {/* Footer */}
            <footer className="border-t border-gray-100 mt-auto">
                <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-6">
                    <p className="text-center text-xs text-gray-400">
                        &copy; 2026 Biodata OCR. Pembuat Teks Akta Otomatis.
                    </p>
                </div>
            </footer>
        </div>
    )
}

export default Layout
