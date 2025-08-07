"use client"

import { useState, useEffect } from "react"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Badge } from "@/components/ui/badge"
import { Trash2, Edit, Plus, Loader2 } from "lucide-react"

interface DataItem {
  id: string
  title: string
  body: string
  created_at: string
  updated_at: string
}

interface ApiResponse {
  success: boolean
  data?: DataItem[]
  message?: string
  error?: string
  count?: number
}

export default function Component() {
  const [title, setTitle] = useState("")
  const [body, setBody] = useState("")
  const [entries, setEntries] = useState<DataItem[]>([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState("")
  const [editingId, setEditingId] = useState<string | null>(null)

  const API_BASE_URL = "http://localhost:8080/api"

  // Load entries from backend
  const loadEntries = async () => {
    setLoading(true)
    setError("")
    try {
      const response = await fetch(`${API_BASE_URL}/data`)
      const result: ApiResponse = await response.json()
      
      if (result.success && result.data) {
        setEntries(result.data)
      } else {
        setError(result.error || "Failed to load entries")
      }
    } catch (err) {
      setError("Failed to connect to server. Make sure the backend is running.")
    } finally {
      setLoading(false)
    }
  }

  // Create new entry
  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!title.trim()) {
      setError("Title is required")
      return
    }

    setLoading(true)
    setError("")
    
    try {
      const response = await fetch(`${API_BASE_URL}/data`, {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
        },
        body: JSON.stringify({
          title: title.trim(),
          body: body.trim(),
        }),
      })

      const result: ApiResponse = await response.json()
      
      if (result.success) {
        setTitle("")
        setBody("")
        await loadEntries() // Reload the list
      } else {
        setError(result.error || "Failed to create entry")
      }
    } catch (err) {
      setError("Failed to connect to server")
    } finally {
      setLoading(false)
    }
  }

  // Update entry
  const handleUpdate = async (id: string) => {
    if (!title.trim()) {
      setError("Title is required")
      return
    }

    setLoading(true)
    setError("")
    
    try {
      const response = await fetch(`${API_BASE_URL}/data/${id}`, {
        method: "PUT",
        headers: {
          "Content-Type": "application/json",
        },
        body: JSON.stringify({
          title: title.trim(),
          body: body.trim(),
        }),
      })

      const result: ApiResponse = await response.json()
      
      if (result.success) {
        setTitle("")
        setBody("")
        setEditingId(null)
        await loadEntries() // Reload the list
      } else {
        setError(result.error || "Failed to update entry")
      }
    } catch (err) {
      setError("Failed to connect to server")
    } finally {
      setLoading(false)
    }
  }

  // Delete entry
  const handleDelete = async (id: string) => {
    if (!confirm("Are you sure you want to delete this entry?")) return

    setLoading(true)
    setError("")
    
    try {
      const response = await fetch(`${API_BASE_URL}/data/${id}`, {
        method: "DELETE",
      })

      const result: ApiResponse = await response.json()
      
      if (result.success) {
        await loadEntries() // Reload the list
      } else {
        setError(result.error || "Failed to delete entry")
      }
    } catch (err) {
      setError("Failed to connect to server")
    } finally {
      setLoading(false)
    }
  }

  // Start editing
  const startEdit = (entry: DataItem) => {
    setEditingId(entry.id)
    setTitle(entry.title)
    setBody(entry.body)
  }

  // Cancel editing
  const cancelEdit = () => {
    setEditingId(null)
    setTitle("")
    setBody("")
  }

  // Load entries on component mount
  useEffect(() => {
    loadEntries()
  }, [])

  return (
    <div className="min-h-screen bg-[#f9f9f9] font-sans" style={{ fontFamily: 'Inter, Poppins, sans-serif' }}>
      <div className="pt-8 px-4">
        <div className="max-w-[800px] mx-auto space-y-6">
          {/* Header */}
          <div className="text-center">
            <h1 className="text-3xl font-bold text-gray-800 mb-2">Entry Manager</h1>
            <p className="text-gray-600">Store your entries in a JSON file via the Go backend</p>
          </div>

          {/* Form */}
          <Card className="shadow-lg">
            <CardHeader>
              <CardTitle className="flex items-center gap-2">
                <Plus className="h-5 w-5" />
                {editingId ? "Edit Entry" : "Add New Entry"}
              </CardTitle>
            </CardHeader>
            <CardContent>
              <form onSubmit={handleSubmit} className="space-y-4">
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-2">
                    Title *
                  </label>
                  <Input
                    type="text"
                    value={title}
                    onChange={(e) => setTitle(e.target.value)}
                    placeholder="Enter title..."
                    className="w-full"
                    required
                  />
                </div>
                
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-2">
                    Description
                  </label>
                  <textarea
                    value={body}
                    onChange={(e) => setBody(e.target.value)}
                    placeholder="Enter description..."
                    className="w-full p-3 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent resize-none"
                    rows={3}
                  />
                </div>

                {error && (
                  <div className="text-red-600 text-sm bg-red-50 p-3 rounded-lg">
                    {error}
                  </div>
                )}
                
                <div className="flex gap-3">
                  {editingId ? (
                    <>
                      <Button
                        type="button"
                        onClick={() => handleUpdate(editingId)}
                        disabled={loading}
                        className="bg-blue-600 hover:bg-blue-700"
                      >
                        {loading ? <Loader2 className="h-4 w-4 animate-spin" /> : "Update"}
                      </Button>
                      <Button
                        type="button"
                        onClick={cancelEdit}
                        variant="outline"
                        disabled={loading}
                      >
                        Cancel
                      </Button>
                    </>
                  ) : (
                    <Button
                      type="submit"
                      disabled={loading}
                      className="bg-green-600 hover:bg-green-700"
                    >
                      {loading ? <Loader2 className="h-4 w-4 animate-spin" /> : "Add Entry"}
                    </Button>
                  )}
                </div>
              </form>
            </CardContent>
          </Card>

          {/* Entries List */}
          <Card className="shadow-lg">
            <CardHeader>
              <CardTitle className="flex items-center justify-between">
                <span>Your Entries ({entries.length})</span>
                <Button
                  onClick={loadEntries}
                  disabled={loading}
                  variant="outline"
                  size="sm"
                >
                  {loading ? <Loader2 className="h-4 w-4 animate-spin" /> : "Refresh"}
                </Button>
              </CardTitle>
            </CardHeader>
            <CardContent>
              {loading && entries.length === 0 ? (
                <div className="text-center py-8">
                  <Loader2 className="h-8 w-8 animate-spin mx-auto mb-4" />
                  <p className="text-gray-600">Loading entries...</p>
                </div>
              ) : entries.length > 0 ? (
                <div className="space-y-4">
                  {entries.map((entry) => (
                    <div
                      key={entry.id}
                      className="border rounded-lg p-4 hover:shadow-md transition-shadow"
                    >
                      <div className="flex items-start justify-between">
                        <div className="flex-1">
                          <div className="flex items-center gap-2 mb-2">
                            <h3 className="text-lg font-semibold text-gray-800">
                              {entry.title}
                            </h3>
                            <Badge variant="secondary" className="text-xs">
                              {new Date(entry.created_at).toLocaleDateString()}
                            </Badge>
                          </div>
                          {entry.body && (
                            <p className="text-gray-600 mb-3">{entry.body}</p>
                          )}
                          <div className="text-xs text-gray-500">
                            Created: {new Date(entry.created_at).toLocaleString()}
                            {entry.updated_at !== entry.created_at && (
                              <span className="ml-4">
                                Updated: {new Date(entry.updated_at).toLocaleString()}
                              </span>
                            )}
                          </div>
                        </div>
                        <div className="flex gap-2 ml-4">
                          <Button
                            onClick={() => startEdit(entry)}
                            variant="outline"
                            size="sm"
                            disabled={loading}
                          >
                            <Edit className="h-4 w-4" />
                          </Button>
                          <Button
                            onClick={() => handleDelete(entry.id)}
                            variant="outline"
                            size="sm"
                            disabled={loading}
                            className="text-red-600 hover:text-red-700"
                          >
                            <Trash2 className="h-4 w-4" />
                          </Button>
                        </div>
                      </div>
                    </div>
                  ))}
                </div>
              ) : (
                <div className="text-center py-8 text-gray-500">
                  No entries yet. Add your first entry above!
                </div>
              )}
            </CardContent>
          </Card>
        </div>
      </div>
    </div>
  )
}
