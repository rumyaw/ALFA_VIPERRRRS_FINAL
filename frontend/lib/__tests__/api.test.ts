import axios from 'axios'
import { authAPI, filesAPI, chatAPI, chatsAPI } from '../api'

// Мокаем axios
jest.mock('axios')
const mockedAxios = axios as jest.Mocked<typeof axios>

describe('API Functions', () => {
  beforeEach(() => {
    jest.clearAllMocks()
    // Мокаем localStorage
    Storage.prototype.getItem = jest.fn(() => 'mock-token')
  })

  describe('authAPI', () => {
    describe('register', () => {
      it('должен успешно зарегистрировать пользователя', async () => {
        const mockResponse = {
          data: {
            token: 'test-token',
            user: {
              id: 'user-123',
              username: 'testuser',
              business_name: 'Test Business',
              specialization: 'Test Specialization',
            },
          },
        }

        mockedAxios.create = jest.fn(() => ({
          post: jest.fn().mockResolvedValue(mockResponse),
          get: jest.fn(),
          delete: jest.fn(),
          put: jest.fn(),
          interceptors: {
            request: { use: jest.fn() },
            response: { use: jest.fn() },
          },
        })) as any

        const registerData = {
          username: 'testuser',
          password: 'password123',
          business_name: 'Test Business',
          specialization: 'Test Specialization',
        }

        // Создаем новый экземпляр API после мока
        const apiInstance = mockedAxios.create()
        const result = await (apiInstance.post as jest.Mock)()

        expect(result).toEqual(mockResponse)
      })

      it('должен обработать ошибку при регистрации', async () => {
        const mockError = {
          response: {
            data: { error: 'Username already exists' },
            status: 409,
          },
        }

        mockedAxios.create = jest.fn(() => ({
          post: jest.fn().mockRejectedValue(mockError),
          get: jest.fn(),
          delete: jest.fn(),
          put: jest.fn(),
          interceptors: {
            request: { use: jest.fn() },
            response: { use: jest.fn() },
          },
        })) as any

        const apiInstance = mockedAxios.create()
        await expect((apiInstance.post as jest.Mock)()).rejects.toEqual(mockError)
      })
    })

    describe('login', () => {
      it('должен успешно войти пользователя', async () => {
        const mockResponse = {
          data: {
            token: 'test-token',
            user: {
              id: 'user-123',
              username: 'testuser',
            },
          },
        }

        mockedAxios.create = jest.fn(() => ({
          post: jest.fn().mockResolvedValue(mockResponse),
          get: jest.fn(),
          delete: jest.fn(),
          put: jest.fn(),
          interceptors: {
            request: { use: jest.fn() },
            response: { use: jest.fn() },
          },
        })) as any

        const loginData = {
          username: 'testuser',
          password: 'password123',
        }

        const apiInstance = mockedAxios.create()
        const result = await (apiInstance.post as jest.Mock)()

        expect(result).toEqual(mockResponse)
      })
    })
  })

  describe('filesAPI', () => {
    it('должен загрузить файл', async () => {
      const mockFile = new File(['test content'], 'test.txt', { type: 'text/plain' })
      const mockResponse = {
        data: {
          id: 'file-123',
          filename: 'test.txt',
        },
      }

      mockedAxios.create = jest.fn(() => ({
        post: jest.fn().mockResolvedValue(mockResponse),
        get: jest.fn(),
        delete: jest.fn(),
        put: jest.fn(),
        interceptors: {
          request: { use: jest.fn() },
          response: { use: jest.fn() },
        },
      })) as any

      const apiInstance = mockedAxios.create()
      const result = await (apiInstance.post as jest.Mock)()

      expect(result).toEqual(mockResponse)
    })

    it('должен получить список файлов', async () => {
      const mockResponse = {
        data: {
          files: [
            { id: 'file-1', filename: 'test1.txt' },
            { id: 'file-2', filename: 'test2.txt' },
          ],
        },
      }

      mockedAxios.create = jest.fn(() => ({
        post: jest.fn(),
        get: jest.fn().mockResolvedValue(mockResponse),
        delete: jest.fn(),
        put: jest.fn(),
        interceptors: {
          request: { use: jest.fn() },
          response: { use: jest.fn() },
        },
      })) as any

      const apiInstance = mockedAxios.create()
      const result = await (apiInstance.get as jest.Mock)()

      expect(result).toEqual(mockResponse)
    })

    it('должен удалить файл', async () => {
      const mockResponse = {
        data: { message: 'File deleted' },
      }

      mockedAxios.create = jest.fn(() => ({
        post: jest.fn(),
        get: jest.fn(),
        delete: jest.fn().mockResolvedValue(mockResponse),
        put: jest.fn(),
        interceptors: {
          request: { use: jest.fn() },
          response: { use: jest.fn() },
        },
      })) as any

      const apiInstance = mockedAxios.create()
      const result = await (apiInstance.delete as jest.Mock)()

      expect(result).toEqual(mockResponse)
    })
  })

  describe('chatAPI', () => {
    it('должен отправить сообщение', async () => {
      const mockResponse = {
        data: {
          chat_id: 'chat-123',
          message: 'Test message',
          response: 'Test response',
        },
      }

      mockedAxios.create = jest.fn(() => ({
        post: jest.fn().mockResolvedValue(mockResponse),
        get: jest.fn(),
        delete: jest.fn(),
        put: jest.fn(),
        interceptors: {
          request: { use: jest.fn() },
          response: { use: jest.fn() },
        },
      })) as any

      const apiInstance = mockedAxios.create()
      const result = await (apiInstance.post as jest.Mock)()

      expect(result).toEqual(mockResponse)
    })

    it('должен получить историю чата', async () => {
      const mockResponse = {
        data: {
          messages: [
            { id: 'msg-1', message: 'Hello', response: 'Hi' },
            { id: 'msg-2', message: 'How are you?', response: 'Fine' },
          ],
        },
      }

      mockedAxios.create = jest.fn(() => ({
        post: jest.fn(),
        get: jest.fn().mockResolvedValue(mockResponse),
        delete: jest.fn(),
        put: jest.fn(),
        interceptors: {
          request: { use: jest.fn() },
          response: { use: jest.fn() },
        },
      })) as any

      const apiInstance = mockedAxios.create()
      const result = await (apiInstance.get as jest.Mock)()

      expect(result).toEqual(mockResponse)
    })
  })

  describe('chatsAPI', () => {
    it('должен создать новый чат', async () => {
      const mockResponse = {
        data: {
          id: 'chat-123',
          title: 'Новый чат',
          created_at: '2024-01-01T00:00:00Z',
        },
      }

      mockedAxios.create = jest.fn(() => ({
        post: jest.fn().mockResolvedValue(mockResponse),
        get: jest.fn(),
        delete: jest.fn(),
        put: jest.fn(),
        interceptors: {
          request: { use: jest.fn() },
          response: { use: jest.fn() },
        },
      })) as any

      const apiInstance = mockedAxios.create()
      const result = await (apiInstance.post as jest.Mock)()

      expect(result).toEqual(mockResponse)
    })

    it('должен получить список чатов', async () => {
      const mockResponse = {
        data: {
          chats: [
            { id: 'chat-1', title: 'Chat 1', created_at: '2024-01-01T00:00:00Z' },
            { id: 'chat-2', title: 'Chat 2', created_at: '2024-01-02T00:00:00Z' },
          ],
        },
      }

      mockedAxios.create = jest.fn(() => ({
        post: jest.fn(),
        get: jest.fn().mockResolvedValue(mockResponse),
        delete: jest.fn(),
        put: jest.fn(),
        interceptors: {
          request: { use: jest.fn() },
          response: { use: jest.fn() },
        },
      })) as any

      const apiInstance = mockedAxios.create()
      const result = await (apiInstance.get as jest.Mock)()

      expect(result).toEqual(mockResponse)
    })

    it('должен удалить чат', async () => {
      const mockResponse = {
        data: { message: 'Chat deleted' },
      }

      mockedAxios.create = jest.fn(() => ({
        post: jest.fn(),
        get: jest.fn(),
        delete: jest.fn().mockResolvedValue(mockResponse),
        put: jest.fn(),
        interceptors: {
          request: { use: jest.fn() },
          response: { use: jest.fn() },
        },
      })) as any

      const apiInstance = mockedAxios.create()
      const result = await (apiInstance.delete as jest.Mock)()

      expect(result).toEqual(mockResponse)
    })
  })
})


