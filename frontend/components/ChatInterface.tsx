'use client'

import { useState, useEffect, useRef } from 'react'
import { chatAPI } from '@/lib/api'
import { useTheme } from 'next-themes'
import { 
  MessageCircle, 
  Users2, 
  TrendingUp,
  BarChart3,
  DollarSign,
  Scale,
  Target,
  Send,
  Download,
  FileJson,
  FileText as FileTextIcon,
  FileSpreadsheet,
  X
} from 'lucide-react'

interface Message {
  id: string
  message: string
  response: string
  category?: string
  created_at: string
  chat_id?: string
}

interface ChatInterfaceProps {
  chatId: string | null
  onChatCreated?: (chatId: string) => void
  onLoadingChange?: (loading: boolean) => void
  onMessageCompleted?: (chatId: string) => void
}

const CATEGORY_BLOCKS = [
  { 
    id: 'financial', 
    title: 'Финансовый анализ', 
    description: 'Анализ прибыли, выручки и расходов',
    icon: <DollarSign size={24} />,
    color: 'from-green-500 to-emerald-600',
    prompt: 'Проанализируй финансовые показатели моего бизнеса. Какая прибыль, выручка и расходы?'
  },
  { 
    id: 'legal', 
    title: 'Юридические вопросы', 
    description: 'Помощь с правовыми аспектами',
    icon: <Scale size={24} />,
    color: 'from-blue-500 to-indigo-600',
    prompt: 'Помоги с юридическими вопросами для моего бизнеса. Что нужно знать?'
  },
  { 
    id: 'hr', 
    title: 'Управление персоналом', 
    description: 'Вопросы по сотрудникам и кадрам',
    icon: <Users2 size={24} />,
    color: 'from-purple-500 to-pink-600',
    prompt: 'Проанализируй информацию о персонале. Какие рекомендации по управлению сотрудниками?'
  },
  { 
    id: 'marketing', 
    title: 'Маркетинг и продвижение', 
    description: 'Стратегии роста и привлечения клиентов',
    icon: <Target size={24} />,
    color: 'from-orange-500 to-red-600',
    prompt: 'Дай рекомендации по маркетингу и продвижению моего бизнеса. Как увеличить продажи?'
  },
  { 
    id: 'growth', 
    title: 'Рост бизнеса', 
    description: 'Стратегии развития и масштабирования',
    icon: <TrendingUp size={24} />,
    color: 'from-cyan-500 to-blue-600',
    prompt: 'Как мой бизнес может расти? Какие стратегии развития ты можешь предложить?'
  },
  { 
    id: 'reports', 
    title: 'Анализ отчетов', 
    description: 'Детальный анализ загруженных данных',
    icon: <BarChart3 size={24} />,
    color: 'from-violet-500 to-purple-600',
    prompt: 'Проанализируй все загруженные отчеты и файлы. Какие выводы можно сделать?'
  },
]

export default function ChatInterface({ chatId, onChatCreated, onLoadingChange, onMessageCompleted }: ChatInterfaceProps) {
  const [messages, setMessages] = useState<Message[]>([])
  const [input, setInput] = useState('')
  const [selectedCategory, setSelectedCategory] = useState<string>('')
  const [loading, setLoading] = useState(false)
  const [currentChatId, setCurrentChatId] = useState<string | null>(chatId)
  const messagesEndRef = useRef<HTMLDivElement>(null)
  const [errorMessage, setErrorMessage] = useState('')
  const [showExportModal, setShowExportModal] = useState(false)
  const [exporting, setExporting] = useState(false)
  const [selectedFormat, setSelectedFormat] = useState<'json' | 'txt' | 'csv'>('json')
  // Редактирование сообщений только при сохранении/экспорте чата
  const [editingMessages, setEditingMessages] = useState<Record<string, { message?: string; response?: string }>>({})

  useEffect(() => {
    setCurrentChatId(chatId)
    if (chatId) {
      loadHistory(chatId)
    } else {
      setMessages([])
    }
  }, [chatId])

  useEffect(() => {
    scrollToBottom()
  }, [messages])

  const scrollToBottom = () => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' })
  }

  const loadHistory = async (chatIdToLoad: string) => {
    try {
      const response = await chatAPI.getHistory(chatIdToLoad)
      if (response.messages && Array.isArray(response.messages)) {
        setMessages(response.messages)
      } else {
        setMessages([])
      }
    } catch (error) {
      console.error('Failed to load chat history:', error)
      setMessages([])
    }
  }

  const handleCategoryClick = (categoryId: string, prompt: string) => {
    setSelectedCategory(categoryId)
    setInput(prompt)
  }

  const handleSend = async (e?: React.FormEvent, customMessage?: string) => {
    if (e) e.preventDefault()
    const messageToSend = customMessage || input.trim()
    if (!messageToSend || loading) return
    setErrorMessage('')

    setInput('')
    setLoading(true)
    if (onLoadingChange) {
      onLoadingChange(true)
    }

    // Добавляем сообщение пользователя сразу
    const tempMessage: Message = {
      id: 'temp',
      message: messageToSend,
      response: '',
      category: selectedCategory,
      created_at: new Date().toISOString(),
      chat_id: currentChatId || undefined,
    }
    setMessages((prev) => [...prev, tempMessage])

    try {
      const response = await chatAPI.sendMessage({
        message: messageToSend,
        category: selectedCategory || undefined,
        chat_id: currentChatId || undefined,
      })

      // Если создан новый чат, обновляем текущий chatId
      if (response.chat_id && !currentChatId) {
        setCurrentChatId(response.chat_id)
        if (onChatCreated) {
          onChatCreated(response.chat_id)
        }
        window.dispatchEvent(new Event('chat-created'))
      }

      // Заменяем временное сообщение на реальное
      setMessages((prev) =>
        prev.map((msg) =>
          msg.id === 'temp'
            ? {
                id: response.id,
                message: response.message,
                response: response.response,
                category: response.category,
                created_at: response.created_at,
                chat_id: response.chat_id,
              }
            : msg
        )
      )
      setSelectedCategory('')

      // Сообщаем наверх, что ответ по чату получен
      const finalChatId = response.chat_id || currentChatId || chatId
      if (finalChatId && onMessageCompleted) {
        onMessageCompleted(finalChatId)
      }
    } catch (error: any) {
      console.error('Failed to send message:', error)
      setMessages((prev) =>
        prev.filter((msg) => msg.id !== 'temp')
      )
      setErrorMessage(error?.message || error?.response?.data?.error || 'Ошибка при отправке сообщения')
    } finally {
      setLoading(false)
      if (onLoadingChange) {
        onLoadingChange(false)
      }
    }
  }

  const handleEditMessage = (messageId: string, field: 'message' | 'response', value: string) => {
    setEditingMessages((prev) => ({
      ...prev,
      [messageId]: {
        ...prev[messageId],
        [field]: value,
      },
    }))
  }

  const handleExport = async () => {
    if (!currentChatId || messages.length === 0) return

    setExporting(true)

    try {
      // Используем отредактированные сообщения для экспорта
      const messagesToExport = messages.map((msg) => {
        const edits = editingMessages[msg.id]
        return {
          ...msg,
          message: edits?.message || msg.message,
          response: edits?.response || msg.response,
        }
      })

      let blob: Blob
      let filename: string

      if (selectedFormat === 'json') {
        const exportData = {
          chat_id: currentChatId,
          exported_at: new Date().toISOString(),
          messages_count: messagesToExport.length,
          messages: messagesToExport,
        }
        blob = new Blob([JSON.stringify(exportData, null, 2)], { type: 'application/json;charset=utf-8' })
        filename = `chat_${currentChatId.substring(0, 8)}_${new Date().toISOString().split('T')[0]}.json`
      } else if (selectedFormat === 'txt') {
        let textContent = `История чата\n`
        textContent += `Экспортировано: ${new Date().toLocaleString('ru-RU')}\n`
        textContent += `Всего сообщений: ${messagesToExport.length}\n\n`
        textContent += '='.repeat(60) + '\n\n'

        messagesToExport.forEach((msg, index) => {
          textContent += `[Сообщение ${index + 1}]\n`
          textContent += `Дата: ${new Date(msg.created_at).toLocaleString('ru-RU')}\n`
          if (msg.category) {
            textContent += `Категория: ${msg.category}\n`
          }
          textContent += `Пользователь: ${msg.message}\n`
          textContent += `Ассистент: ${msg.response}\n`
          textContent += '\n' + '-'.repeat(60) + '\n\n'
        })

        blob = new Blob([textContent], { type: 'text/plain;charset=utf-8' })
        filename = `chat_${currentChatId.substring(0, 8)}_${new Date().toISOString().split('T')[0]}.txt`
      } else {
        let csvContent = 'Дата,Категория,Пользователь,Ассистент\n'
        messagesToExport.forEach((msg) => {
          const date = new Date(msg.created_at).toLocaleString('ru-RU')
          const category = msg.category || 'Общий'
          const userMsg = `"${msg.message.replace(/"/g, '""').replace(/\n/g, ' ')}"`
          const assistantMsg = `"${msg.response.replace(/"/g, '""').replace(/\n/g, ' ')}"`
          csvContent += `${date},"${category}",${userMsg},${assistantMsg}\n`
        })

        blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8' })
        filename = `chat_${currentChatId.substring(0, 8)}_${new Date().toISOString().split('T')[0]}.csv`
      }

      const url = window.URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = filename
      document.body.appendChild(a)
      a.click()
      document.body.removeChild(a)
      window.URL.revokeObjectURL(url)

      setShowExportModal(false)
    } catch (error: any) {
      console.error('Failed to export chat:', error)
      alert('Ошибка при экспорте чата: ' + (error?.response?.data?.error || error?.message || 'Неизвестная ошибка'))
    } finally {
      setExporting(false)
    }
  }

  const { theme } = useTheme()

  return (
    <>
      <div className="bg-white dark:bg-[#1a1a1a] rounded-xl shadow-md dark:shadow-sm h-full flex flex-col border-2 border-gray-300 dark:border-zinc-800">
        {/* Header with Export Button */}
        {messages.length > 0 && currentChatId && (
          <div className="flex items-center justify-between p-3 sm:p-4 border-b-2 border-gray-300 dark:border-zinc-800 bg-white dark:bg-[#1a1a1a]">
            <h3 className="text-sm font-medium text-gray-700 dark:text-gray-300">
              История чата
            </h3>
            <button
              onClick={() => setShowExportModal(true)}
              disabled={exporting}
              className="flex items-center gap-2 px-3 py-1.5 text-sm font-medium text-gray-700 dark:text-gray-300 hover:text-alfa-red dark:hover:text-red-400 hover:bg-gray-100 dark:hover:bg-zinc-800 rounded-lg transition-colors disabled:opacity-50"
            >
              <Download size={16} />
              <span className="hidden sm:inline">Сохранить</span>
            </button>
          </div>
        )}

        {/* Messages */}
        <div className="flex-1 overflow-y-auto p-4 md:p-6 space-y-4">
          {messages.length === 0 ? (
            <div className="h-full flex flex-col items-center justify-center py-12 px-4">
              <div className="text-center mb-8">
                <div className="inline-flex items-center justify-center w-16 h-16 rounded-full bg-alfa-red/10 dark:bg-alfa-red/20 mb-4">
                  <MessageCircle className="text-alfa-red" size={32} />
                </div>
                <h2 className="text-2xl font-bold text-gray-900 dark:text-gray-100 mb-2">
                  Добро пожаловать!
                </h2>
                <p className="text-gray-600 dark:text-gray-400 mb-8">
                  Выберите тему для начала разговора или задайте свой вопрос
                </p>
              </div>
              
              {/* Category Blocks Grid */}
              <div className="w-full max-w-4xl grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3 sm:gap-4">
                {CATEGORY_BLOCKS.map((block) => (
                  <button
                    key={block.id}
                    onClick={() => handleCategoryClick(block.id, block.prompt)}
                    className={`group relative overflow-hidden rounded-xl p-4 sm:p-6 text-left transition-all duration-300 hover:scale-[1.02] hover:shadow-lg bg-gradient-to-br ${block.color} border border-transparent hover:border-white/20`}
                  >
                    <div className="relative z-10">
                      <div className="flex items-center justify-between mb-3">
                        <div className="p-2 bg-white/20 dark:bg-black/20 rounded-lg backdrop-blur-sm">
                          <div className="text-white">
                            {block.icon}
                          </div>
                        </div>
                      </div>
                      <h3 className="text-white font-semibold text-base sm:text-lg mb-1">
                        {block.title}
                      </h3>
                      <p className="text-white/80 text-xs sm:text-sm leading-relaxed">
                        {block.description}
                      </p>
                    </div>
                    <div className="absolute inset-0 bg-gradient-to-t from-black/20 to-transparent opacity-0 group-hover:opacity-100 transition-opacity" />
                  </button>
                ))}
              </div>
            </div>
          ) : (
            <>
              {messages.map((msg) => (
                <div key={msg.id} className="space-y-3">
                  {/* User Message */}
                  <div className="flex justify-end items-start gap-2" title={new Date(msg.created_at).toLocaleString('ru-RU')}>
                    <div className="bg-alfa-red text-white rounded-2xl rounded-tr-sm px-3 py-2.5 sm:px-4 sm:py-3 max-w-[90%] sm:max-w-[85%] md:max-w-[70%] shadow-sm break-words overflow-wrap-anywhere selection:bg-white/70 selection:text-black">
                      <p className="text-xs sm:text-sm leading-relaxed break-words overflow-wrap-anywhere word-break-break-word selection:bg-white/70 selection:text-black">
                        {msg.message}
                      </p>
                    </div>
                  </div>
                  {/* Bot Response */}
                  {msg.response && (
                    <div className="flex justify-start items-start gap-2" title={new Date(msg.created_at).toLocaleString('ru-RU')}>
                      <div className="bg-gray-100 dark:bg-zinc-800 text-gray-900 dark:text-gray-100 rounded-2xl rounded-tl-sm px-3 py-2.5 sm:px-4 sm:py-3 max-w-[90%] sm:max-w-[85%] md:max-w-[70%] shadow-sm dark:shadow-none border-2 border-gray-200 dark:border-transparent break-words overflow-wrap-anywhere selection:bg-alfa-red/10 selection:text-gray-900 dark:selection:bg-alfa-red/30 dark:selection:text-white">
                        <p className="text-xs sm:text-sm leading-relaxed whitespace-pre-wrap break-words overflow-wrap-anywhere word-break-break-word selection:bg-alfa-red/10 selection:text-gray-900 dark:selection:bg-alfa-red/30 dark:selection:text-white">
                          {msg.response}
                        </p>
                      </div>
                    </div>
                  )}
                  {msg.id === 'temp' && loading && (
                    <div className="flex justify-start">
                      <div className="bg-gray-100 dark:bg-zinc-800 rounded-2xl rounded-tl-sm px-4 py-3">
                        <div className="flex space-x-1.5">
                          <div className="w-2 h-2 bg-gray-400 dark:bg-gray-500 rounded-full animate-bounce"></div>
                          <div className="w-2 h-2 bg-gray-400 dark:bg-gray-500 rounded-full animate-bounce" style={{ animationDelay: '0.1s' }}></div>
                          <div className="w-2 h-2 bg-gray-400 dark:bg-gray-500 rounded-full animate-bounce" style={{ animationDelay: '0.2s' }}></div>
                        </div>
                      </div>
                    </div>
                  )}
                </div>
              ))}
              {errorMessage && (
                <div className="bg-red-50 dark:bg-red-900/20 border-2 border-red-200 dark:border-red-800 text-red-800 dark:text-red-200 text-sm px-4 py-3 rounded-lg">
                  {errorMessage}
                </div>
              )}
            </>
          )}
          <div ref={messagesEndRef} />
        </div>

        {/* Input */}
        <form onSubmit={handleSend} className="p-3 sm:p-4 border-t-2 border-gray-300 dark:border-zinc-800 bg-white dark:bg-[#1a1a1a]">
          <div className="flex gap-2">
            <input
              type="text"
              value={input}
              onChange={(e) => setInput(e.target.value)}
              placeholder="Задайте вопрос..."
              disabled={loading}
              className="flex-1 px-3 py-2.5 sm:px-4 sm:py-3 text-sm sm:text-base bg-gray-50 dark:bg-zinc-900 border-2 border-gray-300 dark:border-zinc-700 rounded-xl focus:ring-2 focus:ring-alfa-red focus:border-alfa-red dark:focus:border-transparent outline-none disabled:opacity-50 disabled:cursor-not-allowed text-gray-900 dark:text-gray-100 placeholder-gray-500 dark:placeholder-gray-400 shadow-sm dark:shadow-none"
            />
            <button
              type="submit"
              disabled={loading || !input.trim()}
              className="bg-alfa-red text-white px-4 py-2.5 sm:px-6 sm:py-3 rounded-xl text-sm sm:text-base font-medium hover:bg-red-600 transition-colors disabled:opacity-50 disabled:cursor-not-allowed flex items-center justify-center min-w-[80px] sm:min-w-[100px] shadow-sm"
            >
              {loading ? (
                <div className="w-4 h-4 sm:w-5 sm:h-5 border-2 border-white/30 border-t-white rounded-full animate-spin" />
              ) : (
                <>
                  <Send size={16} className="sm:mr-2 sm:block hidden" />
                  <span className="hidden sm:inline">Отправить</span>
                  <Send size={18} className="sm:hidden" />
                </>
              )}
            </button>
          </div>
          {selectedCategory && (
            <div className="mt-2 text-xs text-gray-500 dark:text-gray-400">
              Категория: {CATEGORY_BLOCKS.find((c) => c.id === selectedCategory)?.title}
            </div>
          )}
        </form>
      </div>

      {/* Export Modal */}
      {showExportModal && (
        <div className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/50 dark:bg-black/70 backdrop-blur-sm">
          <div className="bg-white dark:bg-[#1a1a1a] rounded-2xl shadow-2xl border-2 border-gray-300 dark:border-zinc-800 w-full max-w-4xl max-h-[90vh] flex flex-col">
            <div className="flex items-center justify-between p-4 sm:p-6 border-b-2 border-gray-300 dark:border-zinc-800">
              <h2 className="text-xl font-bold text-gray-900 dark:text-gray-100">
                Сохранение истории чата
              </h2>
              <button
                onClick={() => setShowExportModal(false)}
                className="p-2 text-gray-400 hover:text-gray-600 dark:hover:text-gray-200 transition-colors"
              >
                <X size={24} />
              </button>
            </div>

            <div className="flex-1 overflow-y-auto p-4 sm:p-6 space-y-4">
              {/* Format Selection */}
              <div>
                <label className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-3">
                  Выберите формат экспорта:
                </label>
                <div className="grid grid-cols-1 sm:grid-cols-3 gap-3">
                  <button
                    onClick={() => setSelectedFormat('json')}
                    className={`p-4 rounded-xl border-2 transition-all ${
                      selectedFormat === 'json'
                        ? 'border-alfa-red bg-alfa-red/5 dark:bg-alfa-red/10'
                        : 'border-gray-300 dark:border-zinc-700 hover:border-gray-400 dark:hover:border-zinc-600'
                    }`}
                  >
                    <FileJson size={32} className={`mx-auto mb-2 ${selectedFormat === 'json' ? 'text-alfa-red' : 'text-gray-400'}`} />
                    <div className="text-sm font-medium text-gray-900 dark:text-gray-100">JSON</div>
                    <div className="text-xs text-gray-500 dark:text-gray-400 mt-1">Структурированный</div>
                  </button>
                  <button
                    onClick={() => setSelectedFormat('txt')}
                    className={`p-4 rounded-xl border-2 transition-all ${
                      selectedFormat === 'txt'
                        ? 'border-alfa-red bg-alfa-red/5 dark:bg-alfa-red/10'
                        : 'border-gray-300 dark:border-zinc-700 hover:border-gray-400 dark:hover:border-zinc-600'
                    }`}
                  >
                    <FileTextIcon size={32} className={`mx-auto mb-2 ${selectedFormat === 'txt' ? 'text-alfa-red' : 'text-gray-400'}`} />
                    <div className="text-sm font-medium text-gray-900 dark:text-gray-100">TXT</div>
                    <div className="text-xs text-gray-500 dark:text-gray-400 mt-1">Текстовый</div>
                  </button>
                  <button
                    onClick={() => setSelectedFormat('csv')}
                    className={`p-4 rounded-xl border-2 transition-all ${
                      selectedFormat === 'csv'
                        ? 'border-alfa-red bg-alfa-red/5 dark:bg-alfa-red/10'
                        : 'border-gray-300 dark:border-zinc-700 hover:border-gray-400 dark:hover:border-zinc-600'
                    }`}
                  >
                    <FileSpreadsheet size={32} className={`mx-auto mb-2 ${selectedFormat === 'csv' ? 'text-alfa-red' : 'text-gray-400'}`} />
                    <div className="text-sm font-medium text-gray-900 dark:text-gray-100">CSV</div>
                    <div className="text-xs text-gray-500 dark:text-gray-400 mt-1">Табличный</div>
                  </button>
                </div>
              </div>

              {/* Messages Preview with Editing */}
              <div>
                <label className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-3">
                  История сообщений (можно редактировать):
                </label>
                <div className="space-y-3 max-h-96 overflow-y-auto border-2 border-gray-300 dark:border-zinc-700 rounded-xl p-4 bg-gray-50 dark:bg-zinc-900">
                  {messages.map((msg, index) => (
                    <div key={msg.id} className="space-y-2 p-3 bg-white dark:bg-[#1a1a1a] rounded-lg border-2 border-gray-200 dark:border-zinc-800">
                      <div className="text-xs text-gray-500 dark:text-gray-400 mb-2">
                        Сообщение {index + 1} • {new Date(msg.created_at).toLocaleString('ru-RU')}
                      </div>
                      <div>
                        <div className="text-xs font-medium text-gray-600 dark:text-gray-400 mb-1">Пользователь:</div>
                        <textarea
                          value={editingMessages[msg.id]?.message ?? msg.message}
                          onChange={(e) => handleEditMessage(msg.id, 'message', e.target.value)}
                          className="w-full px-3 py-2 text-sm bg-gray-50 dark:bg-zinc-900 border-2 border-gray-300 dark:border-zinc-700 rounded-lg focus:ring-2 focus:ring-alfa-red focus:border-alfa-red dark:focus:border-transparent outline-none resize-none text-gray-900 dark:text-gray-100"
                          rows={2}
                        />
                      </div>
                      <div>
                        <div className="text-xs font-medium text-gray-600 dark:text-gray-400 mb-1">Ассистент:</div>
                        <textarea
                          value={editingMessages[msg.id]?.response ?? msg.response}
                          onChange={(e) => handleEditMessage(msg.id, 'response', e.target.value)}
                          className="w-full px-3 py-2 text-sm bg-gray-50 dark:bg-zinc-900 border-2 border-gray-300 dark:border-zinc-700 rounded-lg focus:ring-2 focus:ring-alfa-red focus:border-alfa-red dark:focus:border-transparent outline-none resize-none text-gray-900 dark:text-gray-100"
                          rows={4}
                        />
                      </div>
                    </div>
                  ))}
                </div>
              </div>
            </div>

            <div className="flex items-center justify-end gap-3 p-4 sm:p-6 border-t-2 border-gray-300 dark:border-zinc-800">
              <button
                onClick={() => setShowExportModal(false)}
                className="px-4 py-2 text-sm font-medium text-gray-700 dark:text-gray-300 hover:bg-gray-100 dark:hover:bg-zinc-800 rounded-lg transition-colors"
              >
                Отмена
              </button>
              <button
                onClick={handleExport}
                disabled={exporting}
                className="px-6 py-2 bg-alfa-red text-white text-sm font-medium rounded-lg hover:bg-red-600 transition-colors disabled:opacity-50 disabled:cursor-not-allowed flex items-center gap-2"
              >
                {exporting ? (
                  <>
                    <div className="w-4 h-4 border-2 border-white/30 border-t-white rounded-full animate-spin" />
                    Экспорт...
                  </>
                ) : (
                  <>
                    <Download size={16} />
                    Экспортировать
                  </>
                )}
              </button>
            </div>
          </div>
        </div>
      )}
    </>
  )
}
