'use client'

import { useState, useEffect, useRef } from 'react'
import ChatInterface from './ChatInterface'
import ChatList from './ChatList'
import FileUpload from './FileUpload'
import FileList from './FileList'
import Account from './Account'
import Particles from './Particles'
import { useTheme } from 'next-themes'
import { Sun, Moon, MessageSquare, FolderOpen, User, Menu, X } from 'lucide-react'

interface DashboardProps {
  token: string
  onLogout: () => void
}

export default function Dashboard({ onLogout }: DashboardProps) {
  const [activeTab, setActiveTab] = useState<'chat' | 'files' | 'account'>('chat')
  const [selectedChatId, setSelectedChatId] = useState<string | null>(null)
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false)
  const [mobileChatListOpen, setMobileChatListOpen] = useState(false)
  const [chatLoading, setChatLoading] = useState(false)
  const [chatUnreadCounts, setChatUnreadCounts] = useState<Record<string, number>>({})
  const [notifications, setNotifications] = useState<
    Array<{ id: number; type: 'chat' | 'upload'; title: string; message: string; chatId?: string }>
  >([])
  const [hoveredNotificationId, setHoveredNotificationId] = useState<number | null>(null)
  const { theme, setTheme } = useTheme()

  // Рефы для актуальных значений активной вкладки и выбранного чата,
  // чтобы корректно работать внутри асинхронных коллбеков
  const activeTabRef = useRef<'chat' | 'files' | 'account'>(activeTab)
  const selectedChatIdRef = useRef<string | null>(selectedChatId)
  const notificationTimeoutsRef = useRef<Record<number, number>>({})

  useEffect(() => {
    activeTabRef.current = activeTab
  }, [activeTab])

  useEffect(() => {
    selectedChatIdRef.current = selectedChatId
  }, [selectedChatId])

  const unreadTotal = Object.values(chatUnreadCounts).reduce((sum, v) => sum + v, 0)

  const addNotification = (notification: { type: 'chat' | 'upload'; title: string; message: string; chatId?: string }) => {
    setNotifications((prev) => {
      const id = prev.length ? prev[prev.length - 1].id + 1 : 1
      return [...prev, { id, ...notification }]
    })
  }

  // Глобальный слушатель уведомлений о загрузке файлов
  useEffect(() => {
    if (typeof window === 'undefined') return

    const handler = (event: Event) => {
      const detail = (event as CustomEvent<{ filename: string }>).detail
      if (!detail?.filename) return
      addNotification({
        type: 'upload',
        title: 'Файл загружен',
        message: `Файл "${detail.filename}" успешно загружен`,
      })
    }

    window.addEventListener('file-uploaded', handler as EventListener)
    return () => {
      window.removeEventListener('file-uploaded', handler as EventListener)
    }
  }, [])

  // Глобальный обработчик события о новом сообщении от бота
  useEffect(() => {
    if (typeof window === 'undefined') return

    const handler = (event: Event) => {
      const detail = (event as CustomEvent<{ chatId: string }>).detail
      if (!detail?.chatId) return
      const chatId = detail.chatId

      const currentTab = activeTabRef.current
      const currentSelected = selectedChatIdRef.current

      // Если пользователь уже в этом чате на вкладке "Чат-бот" — ничего не помечаем непрочитанным
      if (currentTab === 'chat' && currentSelected === chatId) {
        markChatAsRead(chatId)
        return
      }

      // Иначе увеличиваем счётчик непрочитанного и показываем уведомление
      setChatUnreadCounts((prev) => ({
        ...prev,
        [chatId]: (prev[chatId] || 0) + 1,
      }))
      addNotification({
        type: 'chat',
        title: 'Новое сообщение в чате',
        message: 'В одном из чатов появилось новое сообщение',
        chatId,
      })
    }

    window.addEventListener('chat-message-completed', handler as EventListener)
    return () => {
      window.removeEventListener('chat-message-completed', handler as EventListener)
    }
  }, [])

  // Авто‑скрытие всплывающих уведомлений
  useEffect(() => {
    const timeouts = notificationTimeoutsRef.current

    // Очищаем таймер для уведомления, над которым навели мышь
    if (hoveredNotificationId != null && timeouts[hoveredNotificationId]) {
      clearTimeout(timeouts[hoveredNotificationId])
      delete timeouts[hoveredNotificationId]
    }

    notifications.forEach((n) => {
      // Если уже есть таймер или уведомление сейчас под курсором — пропускаем
      if (timeouts[n.id] || hoveredNotificationId === n.id) return

      // Ставим таймер авто‑закрытия на 12 секунд
      const timeoutId = window.setTimeout(() => {
        setNotifications((prev) => prev.filter((item) => item.id !== n.id))
        delete timeouts[n.id]
      }, 12000)

      timeouts[n.id] = timeoutId
    })

    // При размонтаже очищаем все таймеры
    return () => {
      Object.values(timeouts).forEach((id) => clearTimeout(id))
      notificationTimeoutsRef.current = {}
    }
  }, [notifications, hoveredNotificationId])

  const markChatAsRead = (chatId: string | null | undefined) => {
    if (!chatId) return
    setChatUnreadCounts((prev) => {
      if (!prev[chatId]) return prev
      const { [chatId]: _, ...rest } = prev
      return rest
    })
    setNotifications((prev) => prev.filter((n) => !(n.type === 'chat' && n.chatId === chatId)))
  }

  const tabs = [
    { id: 'chat' as const, label: 'Чат-бот', icon: <MessageSquare size={20} /> },
    { id: 'files' as const, label: 'Файлы', icon: <FolderOpen size={20} /> },
    { id: 'account' as const, label: 'Аккаунт', icon: <User size={20} /> },
  ]

  return (
    <div className="min-h-screen bg-gray-50 dark:bg-[#0f0f0f] transition-colors relative">
      <Particles />
      {/* Header */}
      <header className="bg-white dark:bg-[#1a1a1a] border-b-2 border-gray-300 dark:border-zinc-800 sticky top-0 z-50 backdrop-blur-sm bg-white/95 dark:bg-[#1a1a1a]/95 relative shadow-sm dark:shadow-none">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="flex items-center justify-between h-16">
            <div className="flex items-center space-x-3">
              <div className="bg-gradient-to-br from-alfa-red to-red-600 text-white px-3 py-1.5 rounded-lg text-lg font-bold shadow-sm">
                АЛЬФА
              </div>
              <h1 className="hidden sm:block text-lg font-semibold text-gray-900 dark:text-gray-100">
                Помощник для бизнеса
              </h1>
            </div>
            <div className="flex items-center gap-3">
              <button
                onClick={() => setTheme(theme === 'dark' ? 'light' : 'dark')}
                className="p-2 rounded-lg hover:bg-gray-100 dark:hover:bg-zinc-800 transition-colors text-gray-700 dark:text-gray-300"
                aria-label="Переключить тему"
              >
                {theme === 'dark' ? <Sun size={20} /> : <Moon size={20} />}
              </button>
              <button
                onClick={onLogout}
                className="px-4 py-2 text-sm text-gray-700 dark:text-gray-300 hover:text-alfa-red transition-colors"
              >
                Выйти
              </button>
            </div>
          </div>
        </div>
      </header>

      {/* Main Content */}
      <main className="max-w-7xl mx-auto px-3 sm:px-4 md:px-6 lg:px-8 py-4 sm:py-6 relative z-10">
        {/* Tabs - Desktop */}
        <div className="hidden md:flex bg-white dark:bg-[#1a1a1a] rounded-xl shadow-md dark:shadow-sm mb-4 sm:mb-6 border-2 border-gray-300 dark:border-zinc-800 overflow-hidden">
          {tabs.map((tab) => (
            <button
              key={tab.id}
              onClick={() => {
                setActiveTab(tab.id)
              }}
              className={`flex-1 px-6 py-4 text-center font-medium transition-all flex items-center justify-center gap-2 ${
                activeTab === tab.id
                  ? 'text-alfa-red bg-alfa-red/5 dark:bg-alfa-red/10 border-b-2 border-alfa-red'
                  : 'text-gray-600 dark:text-gray-400 hover:text-alfa-red hover:bg-gray-50 dark:hover:bg-zinc-900'
              }`}
            >
              {tab.icon}
              <span className="flex items-center gap-1">
                {tab.label}
                {tab.id === 'chat' && (chatLoading || unreadTotal > 0) && (
                  <span className="inline-flex items-center justify-center ml-1">
                    <span
                      className={`inline-flex items-center justify-center rounded-full bg-alfa-red text-white text-xs px-2 py-0.5 min-w-[22px] ${
                        chatLoading ? 'animate-pulse' : ''
                      }`}
                    >
                      {unreadTotal > 0 ? (unreadTotal > 9 ? '9+' : unreadTotal) : '…'}
                    </span>
                  </span>
                )}
              </span>
            </button>
          ))}
        </div>

        {/* Tabs - Mobile */}
        <div className="md:hidden mb-4 space-y-2">
          <button
            onClick={() => setMobileMenuOpen(!mobileMenuOpen)}
            className="w-full bg-white dark:bg-[#1a1a1a] rounded-xl px-4 py-3 flex items-center justify-between border-2 border-gray-300 dark:border-zinc-800 shadow-md dark:shadow-sm"
          >
            <div className="flex items-center gap-2">
              {tabs.find(t => t.id === activeTab)?.icon}
              <span className="font-medium text-gray-900 dark:text-gray-100">
                {tabs.find(t => t.id === activeTab)?.label}
                {activeTab !== 'chat' && unreadTotal > 0 && (
                  <span className="ml-2 inline-flex items-center justify-center rounded-full bg-alfa-red text-white text-[10px] px-1.5 py-0.5 min-w-[20px]">
                    {unreadTotal > 9 ? '9+' : unreadTotal}
                  </span>
                )}
              </span>
            </div>
            {mobileMenuOpen ? <X size={20} /> : <Menu size={20} />}
          </button>
          {mobileMenuOpen && (
            <div className="mt-2 bg-white dark:bg-[#1a1a1a] rounded-xl shadow-lg dark:shadow-sm border-2 border-gray-300 dark:border-zinc-800 overflow-hidden">
              {tabs.map((tab) => (
                <button
                  key={tab.id}
                  onClick={() => {
                setActiveTab(tab.id)
                setMobileMenuOpen(false)
                  }}
                  className={`w-full px-4 py-3 text-left flex items-center gap-3 transition-colors ${
                    activeTab === tab.id
                      ? 'bg-alfa-red/5 dark:bg-alfa-red/10 text-alfa-red'
                      : 'text-gray-700 dark:text-gray-300 hover:bg-gray-50 dark:hover:bg-zinc-900'
                  }`}
                >
                  {tab.icon}
                  <span>{tab.label}</span>
                </button>
              ))}
            </div>
          )}
        </div>

        {/* Chat history toggle for mobile and tablet (768px - 1023px) */}
        {activeTab === 'chat' && (
          <div className="lg:hidden mb-4">
            <button
              onClick={() => setMobileChatListOpen(!mobileChatListOpen)}
              className="w-full bg-white dark:bg-[#1a1a1a] rounded-xl px-4 py-3 flex items-center justify-between border-2 border-gray-300 dark:border-zinc-800 shadow-md dark:shadow-sm"
            >
              <span className="font-medium text-gray-900 dark:text-gray-100">
                Список чатов
              </span>
              {mobileChatListOpen ? <X size={18} /> : <Menu size={18} />}
            </button>
            {mobileChatListOpen && (
              <div className="mt-2">
                <div className="max-h-[60vh] overflow-hidden">
                  <ChatList
                    selectedChatId={selectedChatId}
                    onSelectChat={(id) => {
                      setSelectedChatId(id)
                      markChatAsRead(id)
                      setMobileChatListOpen(false)
                    }}
                    onNewChat={() => {
                      setSelectedChatId(null)
                      setMobileChatListOpen(false)
                    }}
                    unreadCounts={chatUnreadCounts}
                  />
                </div>
              </div>
            )}
          </div>
        )}

        {/* Tab Content */}
        <div className={activeTab === 'chat' ? 'flex flex-col lg:flex-row gap-4 h-[calc(100vh-260px)] md:h-[calc(100vh-230px)] lg:h-[calc(100vh-200px)]' : 'hidden'}>
          <div className="hidden lg:block lg:w-64 flex-shrink-0">
            <ChatList
              selectedChatId={selectedChatId}
              onSelectChat={(id) => {
                setSelectedChatId(id)
                markChatAsRead(id)
              }}
              onNewChat={() => setSelectedChatId(null)}
              unreadCounts={chatUnreadCounts}
            />
          </div>
          <div className="flex-1 min-h-0">
            <ChatInterface
              chatId={selectedChatId}
              onChatCreated={setSelectedChatId}
              onLoadingChange={setChatLoading}
              onMessageCompleted={(chatId) => {
                // При новом ответе обновляем историю чатов
                window.dispatchEvent(new Event('chat-updated'))
                // Генерируем глобальное событие, которое обработает актуальное состояние
                window.dispatchEvent(
                  new CustomEvent('chat-message-completed', {
                    detail: { chatId },
                  }),
                )
              }}
            />
          </div>
        </div>
        <div className={activeTab === 'files' ? 'space-y-6' : 'hidden'}>
          <FileUpload />
          <FileList />
        </div>
        {activeTab === 'account' && <Account />}
      </main>

      {/* Уведомления (toast) справа внизу */}
      {notifications.length > 0 && (
        <div className="fixed bottom-4 right-4 z-50 space-y-2 w-72 max-w-[85vw]">
          {notifications.map((n) => (
            <button
              key={n.id}
              onMouseEnter={() => setHoveredNotificationId(n.id)}
              onMouseLeave={() => setHoveredNotificationId((current) => (current === n.id ? null : current))}
              onClick={() => {
                if (n.type === 'upload') {
                  setActiveTab('files')
                  setNotifications((prev) => prev.filter((item) => item.id !== n.id))
                  return
                }
                if (n.type === 'chat' && n.chatId) {
                  setActiveTab('chat')
                  setSelectedChatId(n.chatId)
                  markChatAsRead(n.chatId)
                }
              }}
              className="w-full text-left bg-white dark:bg-[#1a1a1a] border-2 border-gray-300 dark:border-zinc-800 rounded-xl shadow-lg px-4 py-3 hover:border-alfa-red/70 transition-colors"
            >
              <div className="text-xs font-semibold text-gray-500 dark:text-gray-400 mb-1">
                {n.type === 'upload' ? 'Загрузка файлов' : 'Чат-бот'}
              </div>
              <div className="text-sm font-semibold text-gray-900 dark:text-gray-100">
                {n.title}
              </div>
              <div className="text-xs text-gray-600 dark:text-gray-400 mt-1 line-clamp-2">
                {n.message}
              </div>
            </button>
          ))}
        </div>
      )}
    </div>
  )
}
