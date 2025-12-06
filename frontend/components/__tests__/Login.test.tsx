import React from 'react'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import '@testing-library/jest-dom'
import Login from '../Login'
import { authAPI } from '@/lib/api'

// Мокаем API
jest.mock('@/lib/api', () => ({
  authAPI: {
    login: jest.fn(),
    register: jest.fn(),
  },
}))

// Мокаем Particles компонент
jest.mock('../Particles', () => {
  return function MockParticles() {
    return <div data-testid="particles">Particles</div>
  }
})

const mockOnLogin = jest.fn()

describe('Login Component', () => {
  beforeEach(() => {
    jest.clearAllMocks()
  })

  describe('Режим входа', () => {
    it('должен отображать форму входа', () => {
      render(<Login onLogin={mockOnLogin} />)
      
      expect(screen.getByText('Вход')).toBeInTheDocument()
      expect(screen.getByLabelText(/имя пользователя/i)).toBeInTheDocument()
      expect(screen.getByLabelText(/пароль/i)).toBeInTheDocument()
      expect(screen.getByRole('button', { name: /войти/i })).toBeInTheDocument()
    })

    it('должен валидировать обязательные поля', async () => {
      render(<Login onLogin={mockOnLogin} />)
      
      const submitButton = screen.getByRole('button', { name: /войти/i })
      fireEvent.click(submitButton)

      await waitFor(() => {
        const usernameInput = screen.getByLabelText(/имя пользователя/i)
        expect(usernameInput).toBeInvalid()
      })
    })

    it('должен успешно войти при валидных данных', async () => {
      const mockToken = 'test-token-123'
      ;(authAPI.login as jest.Mock).mockResolvedValue({ token: mockToken })

      render(<Login onLogin={mockOnLogin} />)
      
      const usernameInput = screen.getByLabelText(/имя пользователя/i)
      const passwordInput = screen.getByLabelText(/пароль/i)
      const submitButton = screen.getByRole('button', { name: /войти/i })

      fireEvent.change(usernameInput, { target: { value: 'testuser' } })
      fireEvent.change(passwordInput, { target: { value: 'password123' } })
      fireEvent.click(submitButton)

      await waitFor(() => {
        expect(authAPI.login).toHaveBeenCalledWith({
          username: 'testuser',
          password: 'password123',
        })
        expect(mockOnLogin).toHaveBeenCalledWith(mockToken)
      })
    })

    it('должен отображать ошибку при неудачном входе', async () => {
      const errorMessage = 'Invalid credentials'
      ;(authAPI.login as jest.Mock).mockRejectedValue({
        response: { data: { error: errorMessage } },
      })

      render(<Login onLogin={mockOnLogin} />)
      
      const usernameInput = screen.getByLabelText(/имя пользователя/i)
      const passwordInput = screen.getByLabelText(/пароль/i)
      const submitButton = screen.getByRole('button', { name: /войти/i })

      fireEvent.change(usernameInput, { target: { value: 'testuser' } })
      fireEvent.change(passwordInput, { target: { value: 'wrongpassword' } })
      fireEvent.click(submitButton)

      await waitFor(() => {
        expect(screen.getByText(errorMessage)).toBeInTheDocument()
      })
    })

    it('должен показывать индикатор загрузки при отправке формы', async () => {
      ;(authAPI.login as jest.Mock).mockImplementation(
        () => new Promise((resolve) => setTimeout(() => resolve({ token: 'token' }), 100))
      )

      render(<Login onLogin={mockOnLogin} />)
      
      const usernameInput = screen.getByLabelText(/имя пользователя/i)
      const passwordInput = screen.getByLabelText(/пароль/i)
      const submitButton = screen.getByRole('button', { name: /войти/i })

      fireEvent.change(usernameInput, { target: { value: 'testuser' } })
      fireEvent.change(passwordInput, { target: { value: 'password123' } })
      fireEvent.click(submitButton)

      expect(screen.getByText(/загрузка/i)).toBeInTheDocument()
      expect(submitButton).toBeDisabled()

      await waitFor(() => {
        expect(mockOnLogin).toHaveBeenCalled()
      })
    })
  })

  describe('Режим регистрации', () => {
    it('должен переключаться на режим регистрации', () => {
      render(<Login onLogin={mockOnLogin} />)
      
      const switchButton = screen.getByText(/нет аккаунта/i)
      fireEvent.click(switchButton)

      expect(screen.getByText('Регистрация')).toBeInTheDocument()
      expect(screen.getByLabelText(/название бизнеса/i)).toBeInTheDocument()
      expect(screen.getByLabelText(/специализация бизнеса/i)).toBeInTheDocument()
      expect(screen.getByRole('button', { name: /зарегистрироваться/i })).toBeInTheDocument()
    })

    it('должен валидировать поля при регистрации', async () => {
      render(<Login onLogin={mockOnLogin} />)
      
      const switchButton = screen.getByText(/нет аккаунта/i)
      fireEvent.click(switchButton)

      const submitButton = screen.getByRole('button', { name: /зарегистрироваться/i })
      fireEvent.click(submitButton)

      await waitFor(() => {
        const businessNameInput = screen.getByLabelText(/название бизнеса/i)
        expect(businessNameInput).toBeInvalid()
      })
    })

    it('должен показывать ошибку при пустом названии бизнеса', async () => {
      render(<Login onLogin={mockOnLogin} />)
      
      const switchButton = screen.getByText(/нет аккаунта/i)
      fireEvent.click(switchButton)

      const usernameInput = screen.getByLabelText(/имя пользователя/i)
      const passwordInput = screen.getByLabelText(/пароль/i)
      const submitButton = screen.getByRole('button', { name: /зарегистрироваться/i })

      fireEvent.change(usernameInput, { target: { value: 'testuser' } })
      fireEvent.change(passwordInput, { target: { value: 'password123' } })
      fireEvent.click(submitButton)

      await waitFor(() => {
        expect(screen.getByText(/укажите название вашего бизнеса/i)).toBeInTheDocument()
      })
    })

    it('должен показывать ошибку при пустой специализации', async () => {
      render(<Login onLogin={mockOnLogin} />)
      
      const switchButton = screen.getByText(/нет аккаунта/i)
      fireEvent.click(switchButton)

      const usernameInput = screen.getByLabelText(/имя пользователя/i)
      const passwordInput = screen.getByLabelText(/пароль/i)
      const businessNameInput = screen.getByLabelText(/название бизнеса/i)
      const submitButton = screen.getByRole('button', { name: /зарегистрироваться/i })

      fireEvent.change(usernameInput, { target: { value: 'testuser' } })
      fireEvent.change(passwordInput, { target: { value: 'password123' } })
      fireEvent.change(businessNameInput, { target: { value: 'Test Business' } })
      fireEvent.click(submitButton)

      await waitFor(() => {
        expect(screen.getByText(/укажите специализацию вашего бизнеса/i)).toBeInTheDocument()
      })
    })

    it('должен успешно зарегистрировать пользователя', async () => {
      const mockToken = 'test-token-123'
      ;(authAPI.register as jest.Mock).mockResolvedValue({ token: mockToken })

      render(<Login onLogin={mockOnLogin} />)
      
      const switchButton = screen.getByText(/нет аккаунта/i)
      fireEvent.click(switchButton)

      const usernameInput = screen.getByLabelText(/имя пользователя/i)
      const passwordInput = screen.getByLabelText(/пароль/i)
      const businessNameInput = screen.getByLabelText(/название бизнеса/i)
      const specializationInput = screen.getByLabelText(/специализация бизнеса/i)
      const submitButton = screen.getByRole('button', { name: /зарегистрироваться/i })

      fireEvent.change(usernameInput, { target: { value: 'testuser' } })
      fireEvent.change(passwordInput, { target: { value: 'password123' } })
      fireEvent.change(businessNameInput, { target: { value: 'Test Business' } })
      fireEvent.change(specializationInput, { target: { value: 'Test Specialization' } })
      fireEvent.click(submitButton)

      await waitFor(() => {
        expect(authAPI.register).toHaveBeenCalledWith({
          username: 'testuser',
          password: 'password123',
          business_name: 'Test Business',
          specialization: 'Test Specialization',
        })
        expect(mockOnLogin).toHaveBeenCalledWith(mockToken)
      })
    })
  })
})


