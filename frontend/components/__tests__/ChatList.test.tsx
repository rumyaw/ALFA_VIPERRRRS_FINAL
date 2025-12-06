import React from 'react'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import '@testing-library/jest-dom'
import ChatList from '../ChatList'
import { chatsAPI, Chat } from '@/lib/api'

// Мокаем API
jest.mock('@/lib/api', () => ({
  chatsAPI: {
    getAll: jest.fn(),
    delete: jest.fn(),
  },
}))

const mockChats: Chat[] = [
  {
    id: 'chat-1',
    title: 'Test Chat 1',
    created_at: '2024-01-01T10:00:00Z',
    updated_at: '2024-01-01T10:00:00Z',
  },
  {
    id: 'chat-2',
    title: 'Test Chat 2',
    created_at: '2024-01-02T10:00:00Z',
    updated_at: '2024-01-02T10:00:00Z',
  },
  {
    id: 'chat-3',
    title: '',
    created_at: '2024-01-03T10:00:00Z',
    updated_at: '2024-01-03T10:00:00Z',
  },
]

describe('ChatList Component', () => {
  const mockOnSelectChat = jest.fn()
  const mockOnNewChat = jest.fn()

  beforeEach(() => {
    jest.clearAllMocks()
    // Мокаем window.confirm
    window.confirm = jest.fn(() => true)
  })

  it('должен отображать индикатор загрузки', () => {
    ;(chatsAPI.getAll as jest.Mock).mockImplementation(
      () => new Promise((resolve) => setTimeout(() => resolve({ chats: [] }), 100))
    )

    render(
      <ChatList
        selectedChatId={null}
        onSelectChat={mockOnSelectChat}
        onNewChat={mockOnNewChat}
      />
    )

    expect(screen.getByText(/загрузка/i)).toBeInTheDocument()
  })

  it('должен отображать список чатов', async () => {
    ;(chatsAPI.getAll as jest.Mock).mockResolvedValue({ chats: mockChats })

    render(
      <ChatList
        selectedChatId={null}
        onSelectChat={mockOnSelectChat}
        onNewChat={mockOnNewChat}
      />
    )

    await waitFor(() => {
      expect(screen.getByText('Test Chat 1')).toBeInTheDocument()
      expect(screen.getByText('Test Chat 2')).toBeInTheDocument()
    })
  })

  it('должен отображать сообщение при отсутствии чатов', async () => {
    ;(chatsAPI.getAll as jest.Mock).mockResolvedValue({ chats: [] })

    render(
      <ChatList
        selectedChatId={null}
        onSelectChat={mockOnSelectChat}
        onNewChat={mockOnNewChat}
      />
    )

    await waitFor(() => {
      expect(screen.getByText(/нет чатов/i)).toBeInTheDocument()
      expect(screen.getByText(/создайте новый чат/i)).toBeInTheDocument()
    })
  })

  it('должен вызывать onSelectChat при клике на чат', async () => {
    ;(chatsAPI.getAll as jest.Mock).mockResolvedValue({ chats: mockChats })

    render(
      <ChatList
        selectedChatId={null}
        onSelectChat={mockOnSelectChat}
        onNewChat={mockOnNewChat}
      />
    )

    await waitFor(() => {
      expect(screen.getByText('Test Chat 1')).toBeInTheDocument()
    })

    const chatElement = screen.getByText('Test Chat 1')
    fireEvent.click(chatElement)

    expect(mockOnSelectChat).toHaveBeenCalledWith('chat-1')
  })

  it('должен выделять выбранный чат', async () => {
    ;(chatsAPI.getAll as jest.Mock).mockResolvedValue({ chats: mockChats })

    render(
      <ChatList
        selectedChatId="chat-1"
        onSelectChat={mockOnSelectChat}
        onNewChat={mockOnNewChat}
      />
    )

    await waitFor(() => {
      const selectedChat = screen.getByText('Test Chat 1').closest('div')
      expect(selectedChat).toHaveClass('bg-alfa-red')
    })
  })

  it('должен вызывать onNewChat при клике на кнопку "Новый чат"', () => {
    ;(chatsAPI.getAll as jest.Mock).mockResolvedValue({ chats: mockChats })

    render(
      <ChatList
        selectedChatId={null}
        onSelectChat={mockOnSelectChat}
        onNewChat={mockOnNewChat}
      />
    )

    const newChatButton = screen.getByText(/новый чат/i)
    fireEvent.click(newChatButton)

    expect(mockOnNewChat).toHaveBeenCalled()
  })

  it('должен отображать "Без названия" для чата без заголовка', async () => {
    ;(chatsAPI.getAll as jest.Mock).mockResolvedValue({ chats: mockChats })

    render(
      <ChatList
        selectedChatId={null}
        onSelectChat={mockOnSelectChat}
        onNewChat={mockOnNewChat}
      />
    )

    await waitFor(() => {
      expect(screen.getByText('Без названия')).toBeInTheDocument()
    })
  })

  it('должен удалять чат при подтверждении', async () => {
    ;(chatsAPI.getAll as jest.Mock).mockResolvedValue({ chats: mockChats })
    ;(chatsAPI.delete as jest.Mock).mockResolvedValue({})

    render(
      <ChatList
        selectedChatId={null}
        onSelectChat={mockOnSelectChat}
        onNewChat={mockOnNewChat}
      />
    )

    await waitFor(() => {
      expect(screen.getByText('Test Chat 1')).toBeInTheDocument()
    })

    // Находим кнопку удаления (она появляется при hover)
    const chatElement = screen.getByText('Test Chat 1').closest('div')
    if (chatElement) {
      // Симулируем hover для показа кнопки удаления
      fireEvent.mouseEnter(chatElement)
      
      // Ищем кнопку удаления (×)
      const deleteButton = chatElement.querySelector('button')
      if (deleteButton) {
        fireEvent.click(deleteButton)
        
        await waitFor(() => {
          expect(window.confirm).toHaveBeenCalled()
          expect(chatsAPI.delete).toHaveBeenCalledWith('chat-1')
        })
      }
    }
  })

  it('не должен удалять чат при отмене подтверждения', async () => {
    window.confirm = jest.fn(() => false)
    ;(chatsAPI.getAll as jest.Mock).mockResolvedValue({ chats: mockChats })

    render(
      <ChatList
        selectedChatId={null}
        onSelectChat={mockOnSelectChat}
        onNewChat={mockOnNewChat}
      />
    )

    await waitFor(() => {
      expect(screen.getByText('Test Chat 1')).toBeInTheDocument()
    })

    const chatElement = screen.getByText('Test Chat 1').closest('div')
    if (chatElement) {
      fireEvent.mouseEnter(chatElement)
      const deleteButton = chatElement.querySelector('button')
      if (deleteButton) {
        fireEvent.click(deleteButton)
        
        await waitFor(() => {
          expect(window.confirm).toHaveBeenCalled()
          expect(chatsAPI.delete).not.toHaveBeenCalled()
        })
      }
    }
  })

  it('должен вызывать onNewChat при удалении выбранного чата', async () => {
    ;(chatsAPI.getAll as jest.Mock).mockResolvedValue({ chats: mockChats })
    ;(chatsAPI.delete as jest.Mock).mockResolvedValue({})

    render(
      <ChatList
        selectedChatId="chat-1"
        onSelectChat={mockOnSelectChat}
        onNewChat={mockOnNewChat}
      />
    )

    await waitFor(() => {
      expect(screen.getByText('Test Chat 1')).toBeInTheDocument()
    })

    const chatElement = screen.getByText('Test Chat 1').closest('div')
    if (chatElement) {
      fireEvent.mouseEnter(chatElement)
      const deleteButton = chatElement.querySelector('button')
      if (deleteButton) {
        fireEvent.click(deleteButton)
        
        await waitFor(() => {
          expect(mockOnNewChat).toHaveBeenCalled()
        })
      }
    }
  })

  it('должен отображать непрочитанные сообщения', async () => {
    ;(chatsAPI.getAll as jest.Mock).mockResolvedValue({ chats: mockChats })

    const unreadCounts = {
      'chat-1': 3,
      'chat-2': 0,
    }

    render(
      <ChatList
        selectedChatId={null}
        onSelectChat={mockOnSelectChat}
        onNewChat={mockOnNewChat}
        unreadCounts={unreadCounts}
      />
    )

    await waitFor(() => {
      expect(screen.getByText('+3')).toBeInTheDocument()
    })
  })

  it('должен обновлять список при событии chat-created', async () => {
    ;(chatsAPI.getAll as jest.Mock)
      .mockResolvedValueOnce({ chats: mockChats })
      .mockResolvedValueOnce({ chats: [...mockChats, { id: 'chat-4', title: 'New Chat', created_at: '2024-01-04T10:00:00Z', updated_at: '2024-01-04T10:00:00Z' }] })

    render(
      <ChatList
        selectedChatId={null}
        onSelectChat={mockOnSelectChat}
        onNewChat={mockOnNewChat}
      />
    )

    await waitFor(() => {
      expect(screen.getByText('Test Chat 1')).toBeInTheDocument()
    })

    // Симулируем событие chat-created
    window.dispatchEvent(new Event('chat-created'))

    await waitFor(() => {
      expect(chatsAPI.getAll).toHaveBeenCalledTimes(2)
    })
  })
})


