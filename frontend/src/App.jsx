import { Routes, Route } from 'react-router-dom'
import Layout from './components/Layout'
import InputKTP from './pages/InputKTP'

function App() {
    return (
        <Layout>
            <Routes>
                <Route path="/" element={<InputKTP />} />
            </Routes>
        </Layout>
    )
}

export default App
