'use client'

import { useState, useEffect, useRef } from 'react'
import { userAPI } from '@/lib/api'
import { Camera, Save, X, Lock } from 'lucide-react'

interface User {
  id: string
  login: string
  username: string
  business_name: string
  specialization: string
  avatar_path: string | null
  created_at: string
}

interface Stats {
  files_count: number
  messages_count: number
}

export default function Account() {
  const [user, setUser] = useState<User | null>(null)
  const [stats, setStats] = useState<Stats | null>(null)
  const [loading, setLoading] = useState(true)
  const [editing, setEditing] = useState(false)
  const [changingPassword, setChangingPassword] = useState(false)
  const [uploadingAvatar, setUploadingAvatar] = useState(false)
  
  // Форма редактирования
  const [formData, setFormData] = useState({
    username: '',
    business_name: '',
    specialization: '',
  })
  
  // Форма смены пароля
  const [passwordData, setPasswordData] = useState({
    old_password: '',
    new_password: '',
    confirm_password: '',
  })
  
  const [error, setError] = useState('')
  const [success, setSuccess] = useState('')
  const fileInputRef = useRef<HTMLInputElement>(null)

  useEffect(() => {
    loadUserData()
  }, [])

  const loadUserData = async () => {
    try {
      setLoading(true)
      const response = await userAPI.getProfile()
      setUser(response.user)
      setStats(response.stats)
      setFormData({
        username: response.user.username,
        business_name: response.user.business_name,
        specialization: response.user.specialization,
      })
    } catch (error) {
      console.error('Failed to load user data:', error)
      setError('Не удалось загрузить данные профиля')
    } finally {
      setLoading(false)
    }
  }

  const handleEdit = () => {
    setEditing(true)
    setError('')
    setSuccess('')
  }

  const handleCancel = () => {
    setEditing(false)
    setChangingPassword(false)
    if (user) {
      setFormData({
        username: user.username,
        business_name: user.business_name,
        specialization: user.specialization,
      })
    }
    setPasswordData({
      old_password: '',
      new_password: '',
      confirm_password: '',
    })
    setError('')
    setSuccess('')
  }

  const handleSave = async () => {
    try {
      setError('')
      setSuccess('')
      
      if (!formData.username.trim()) {
        setError('Имя не может быть пустым')
        return
      }
      
      const response = await userAPI.updateProfile(formData)
      setUser(response.user)
      setEditing(false)
      setSuccess('Профиль успешно обновлен')
      setTimeout(() => setSuccess(''), 3000)
    } catch (err: any) {
      setError(err.response?.data?.error || 'Не удалось обновить профиль')
    }
  }

  const handleChangePassword = async () => {
    try {
      setError('')
      setSuccess('')
      
      if (passwordData.new_password.length < 6) {
        setError('Новый пароль должен содержать минимум 6 символов')
        return
      }
      
      if (passwordData.new_password !== passwordData.confirm_password) {
        setError('Пароли не совпадают')
        return
      }
      
      await userAPI.changePassword({
        old_password: passwordData.old_password,
        new_password: passwordData.new_password,
      })
      
      setChangingPassword(false)
      setPasswordData({
        old_password: '',
        new_password: '',
        confirm_password: '',
      })
      setSuccess('Пароль успешно изменен')
      setTimeout(() => setSuccess(''), 3000)
    } catch (err: any) {
      setError(err.response?.data?.error || 'Не удалось изменить пароль')
    }
  }

  const handleAvatarClick = () => {
    fileInputRef.current?.click()
  }

  const handleAvatarChange = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0]
    if (!file) return

    // Проверка типа файла
    if (!file.type.startsWith('image/')) {
      setError('Пожалуйста, выберите изображение')
      return
    }

    // Проверка размера (5MB)
    if (file.size > 5 * 1024 * 1024) {
      setError('Размер файла не должен превышать 5MB')
      return
    }

    try {
      setUploadingAvatar(true)
      setError('')
      setSuccess('')
      
      const response = await userAPI.uploadAvatar(file)
      if (user) {
        setUser({ ...user, avatar_path: response.avatar_path })
      }
      setSuccess('Аватар успешно загружен')
      setTimeout(() => setSuccess(''), 3000)
    } catch (err: any) {
      setError(err.response?.data?.error || 'Не удалось загрузить аватар')
    } finally {
      setUploadingAvatar(false)
      if (fileInputRef.current) {
        fileInputRef.current.value = ''
      }
    }
  }

  const getAvatarUrl = () => {
    if (!user?.avatar_path) return null
    const API_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080'
    return `${API_URL}/uploads/${user.avatar_path}`
  }

  const formatDate = (dateString: string) => {
    const date = new Date(dateString)
    return date.toLocaleDateString('ru-RU', {
      year: 'numeric',
      month: 'long',
      day: 'numeric',
    })
  }

  if (loading) {
    return (
      <div className="bg-white dark:bg-[#1a1a1a] rounded-xl shadow-sm border border-gray-200 dark:border-zinc-800 p-6">
        <div className="text-center py-8 text-gray-500 dark:text-gray-400">Загрузка...</div>
      </div>
    )
  }

  return (
    <div className="space-y-6">
      {/* Аватар и основная информация */}
      <div className="bg-white dark:bg-[#1a1a1a] rounded-xl shadow-md dark:shadow-sm border-2 border-gray-300 dark:border-zinc-800 p-6">
        <div className="flex flex-col sm:flex-row items-center sm:items-start gap-6 mb-6">
          <div className="relative">
            <div className="w-32 h-32 rounded-full bg-gradient-to-br from-alfa-red to-red-600 flex items-center justify-center text-white text-4xl font-bold overflow-hidden">
              {user?.avatar_path ? (
                <img
                  src={getAvatarUrl() || ''}
                  alt="Avatar"
                  className="w-full h-full object-cover"
                />
              ) : (
                <span>{user?.username?.charAt(0).toUpperCase() || 'U'}</span>
              )}
            </div>
            <button
              onClick={handleAvatarClick}
              disabled={uploadingAvatar}
              className="absolute bottom-0 right-0 bg-alfa-red text-white p-2 rounded-full shadow-lg hover:bg-red-600 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
            >
              {uploadingAvatar ? (
                <div className="w-5 h-5 border-2 border-white/30 border-t-white rounded-full animate-spin" />
              ) : (
                <Camera size={20} />
              )}
            </button>
            <input
              ref={fileInputRef}
              type="file"
              accept="image/*"
              onChange={handleAvatarChange}
              className="hidden"
            />
          </div>
          <div className="flex-1 text-center sm:text-left">
            <h2 className="text-2xl font-bold text-gray-900 dark:text-gray-100 mb-2">
              {user?.username || 'Пользователь'}
            </h2>
            <p className="text-gray-600 dark:text-gray-400 mb-1">
              Логин: <span className="font-medium">{user?.login}</span>
            </p>
            <p className="text-sm text-gray-500 dark:text-gray-500">
              Зарегистрирован: {user?.created_at ? formatDate(user.created_at) : ''}
            </p>
          </div>
        </div>

        {error && (
          <div className="mb-4 bg-red-50 dark:bg-red-900/20 border border-red-200 dark:border-red-800 text-red-800 dark:text-red-200 px-4 py-3 rounded-xl text-sm">
            {error}
          </div>
        )}

        {success && (
          <div className="mb-4 bg-green-50 dark:bg-green-900/20 border border-green-200 dark:border-green-800 text-green-800 dark:text-green-200 px-4 py-3 rounded-xl text-sm">
            {success}
          </div>
        )}
      </div>

      {/* Информация о пользователе */}
      <div className="bg-white dark:bg-[#1a1a1a] rounded-xl shadow-md dark:shadow-sm border-2 border-gray-300 dark:border-zinc-800 p-6">
        <div className="flex items-center justify-between mb-4">
          <h2 className="text-xl font-semibold text-gray-900 dark:text-gray-100">
            👤 Информация об аккаунте
          </h2>
          {!editing && !changingPassword && (
            <button
              onClick={handleEdit}
              className="px-4 py-2 bg-alfa-red text-white rounded-xl hover:bg-red-600 transition-colors text-sm font-medium flex items-center gap-2"
            >
              <Save size={16} />
              Редактировать
            </button>
          )}
        </div>

        {editing ? (
          <div className="space-y-4">
            <div>
              <label className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                Имя (для обращения бота)
              </label>
              <input
                type="text"
                value={formData.username}
                onChange={(e) => setFormData({ ...formData, username: e.target.value })}
                className="w-full px-4 py-3 bg-gray-50 dark:bg-zinc-900 border border-gray-200 dark:border-zinc-700 rounded-xl focus:ring-2 focus:ring-alfa-red focus:border-transparent outline-none text-gray-900 dark:text-gray-100"
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                Название бизнеса
              </label>
              <input
                type="text"
                value={formData.business_name}
                onChange={(e) => setFormData({ ...formData, business_name: e.target.value })}
                className="w-full px-4 py-3 bg-gray-50 dark:bg-zinc-900 border border-gray-200 dark:border-zinc-700 rounded-xl focus:ring-2 focus:ring-alfa-red focus:border-transparent outline-none text-gray-900 dark:text-gray-100"
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                Специализация бизнеса
              </label>
              <input
                type="text"
                value={formData.specialization}
                onChange={(e) => setFormData({ ...formData, specialization: e.target.value })}
                className="w-full px-4 py-3 bg-gray-50 dark:bg-zinc-900 border border-gray-200 dark:border-zinc-700 rounded-xl focus:ring-2 focus:ring-alfa-red focus:border-transparent outline-none text-gray-900 dark:text-gray-100"
              />
            </div>
            <div className="flex gap-3">
              <button
                onClick={handleSave}
                className="flex-1 px-4 py-3 bg-alfa-red text-white rounded-xl hover:bg-red-600 transition-colors font-medium flex items-center justify-center gap-2"
              >
                <Save size={18} />
                Сохранить
              </button>
              <button
                onClick={handleCancel}
                className="px-4 py-3 bg-gray-200 dark:bg-zinc-800 text-gray-700 dark:text-gray-300 rounded-xl hover:bg-gray-300 dark:hover:bg-zinc-700 transition-colors font-medium flex items-center justify-center gap-2"
              >
                <X size={18} />
                Отмена
              </button>
            </div>
          </div>
        ) : (
          <div className="space-y-4">
            <div className="p-4 bg-gray-50 dark:bg-zinc-900 rounded-xl border-2 border-gray-200 dark:border-zinc-700 shadow-sm dark:shadow-none">
              <label className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                Логин (нельзя изменить)
              </label>
              <p className="text-lg font-semibold text-gray-900 dark:text-gray-100">{user?.login}</p>
            </div>
            <div className="p-4 bg-gray-50 dark:bg-zinc-900 rounded-xl border-2 border-gray-200 dark:border-zinc-700 shadow-sm dark:shadow-none">
              <label className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                Имя (для обращения бота)
              </label>
              <p className="text-lg font-semibold text-gray-900 dark:text-gray-100">{user?.username}</p>
            </div>
            {user?.business_name && (
              <div className="p-4 bg-gray-50 dark:bg-zinc-900 rounded-xl border-2 border-gray-200 dark:border-zinc-700 shadow-sm dark:shadow-none">
                <label className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                  Название бизнеса
                </label>
                <p className="text-lg text-gray-900 dark:text-gray-100">{user.business_name}</p>
              </div>
            )}
            <div className="p-4 bg-gray-50 dark:bg-zinc-900 rounded-xl border-2 border-gray-200 dark:border-zinc-700 shadow-sm dark:shadow-none">
              <label className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                Специализация бизнеса
              </label>
              <p className="text-lg text-gray-900 dark:text-gray-100">{user?.specialization}</p>
            </div>
          </div>
        )}
      </div>

      {/* Смена пароля */}
      <div className="bg-white dark:bg-[#1a1a1a] rounded-xl shadow-md dark:shadow-sm border-2 border-gray-300 dark:border-zinc-800 p-6">
        <div className="flex items-center justify-between mb-4">
          <h2 className="text-xl font-semibold text-gray-900 dark:text-gray-100">
            🔒 Безопасность
          </h2>
          {!changingPassword && !editing && (
            <button
              onClick={() => setChangingPassword(true)}
              className="px-4 py-2 bg-gray-200 dark:bg-zinc-800 text-gray-700 dark:text-gray-300 rounded-xl hover:bg-gray-300 dark:hover:bg-zinc-700 transition-colors text-sm font-medium flex items-center gap-2"
            >
              <Lock size={16} />
              Изменить пароль
            </button>
          )}
        </div>

        {changingPassword ? (
          <div className="space-y-4">
            <div>
              <label className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                Текущий пароль
              </label>
              <input
                type="password"
                value={passwordData.old_password}
                onChange={(e) => setPasswordData({ ...passwordData, old_password: e.target.value })}
                className="w-full px-4 py-3 bg-gray-50 dark:bg-zinc-900 border border-gray-200 dark:border-zinc-700 rounded-xl focus:ring-2 focus:ring-alfa-red focus:border-transparent outline-none text-gray-900 dark:text-gray-100"
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                Новый пароль
              </label>
              <input
                type="password"
                value={passwordData.new_password}
                onChange={(e) => setPasswordData({ ...passwordData, new_password: e.target.value })}
                minLength={6}
                className="w-full px-4 py-3 bg-gray-50 dark:bg-zinc-900 border border-gray-200 dark:border-zinc-700 rounded-xl focus:ring-2 focus:ring-alfa-red focus:border-transparent outline-none text-gray-900 dark:text-gray-100"
              />
              <p className="mt-1 text-xs text-gray-500 dark:text-gray-400">
                Минимум 6 символов
              </p>
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
                Подтвердите новый пароль
              </label>
              <input
                type="password"
                value={passwordData.confirm_password}
                onChange={(e) => setPasswordData({ ...passwordData, confirm_password: e.target.value })}
                className="w-full px-4 py-3 bg-gray-50 dark:bg-zinc-900 border border-gray-200 dark:border-zinc-700 rounded-xl focus:ring-2 focus:ring-alfa-red focus:border-transparent outline-none text-gray-900 dark:text-gray-100"
              />
            </div>
            <div className="flex gap-3">
              <button
                onClick={handleChangePassword}
                className="flex-1 px-4 py-3 bg-alfa-red text-white rounded-xl hover:bg-red-600 transition-colors font-medium"
              >
                Изменить пароль
              </button>
              <button
                onClick={handleCancel}
                className="px-4 py-3 bg-gray-200 dark:bg-zinc-800 text-gray-700 dark:text-gray-300 rounded-xl hover:bg-gray-300 dark:hover:bg-zinc-700 transition-colors font-medium flex items-center justify-center gap-2"
              >
                <X size={18} />
                Отмена
              </button>
            </div>
          </div>
        ) : (
          <p className="text-gray-600 dark:text-gray-400">
            Нажмите "Изменить пароль" для смены пароля
          </p>
        )}
      </div>

      {/* Статистика */}
      {stats && (
        <div className="bg-white dark:bg-[#1a1a1a] rounded-xl shadow-md dark:shadow-sm border-2 border-gray-300 dark:border-zinc-800 p-6">
          <h2 className="text-xl font-semibold text-gray-900 dark:text-gray-100 mb-4">
            📊 Статистика
          </h2>
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div className="bg-gray-50 dark:bg-zinc-900 rounded-xl p-4 border-2 border-gray-200 dark:border-zinc-700 shadow-sm dark:shadow-none">
              <div className="text-sm text-gray-600 dark:text-gray-400 mb-1">Загружено файлов</div>
              <div className="text-2xl font-bold text-alfa-red">{stats.files_count}</div>
            </div>
            <div className="bg-gray-50 dark:bg-zinc-900 rounded-xl p-4 border-2 border-gray-200 dark:border-zinc-700 shadow-sm dark:shadow-none">
              <div className="text-sm text-gray-600 dark:text-gray-400 mb-1">Сообщений в чате</div>
              <div className="text-2xl font-bold text-alfa-red">{stats.messages_count}</div>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}
