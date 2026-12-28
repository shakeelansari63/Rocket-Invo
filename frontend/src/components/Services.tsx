import React, { useEffect, useState } from 'react'
import { Table, Button, Modal, Form, Input, InputNumber, Select, Space, Popconfirm, message, Tag } from 'antd'
import { PlusOutlined, EditOutlined, DeleteOutlined } from '@ant-design/icons'
import { Service } from '../types'

const Services: React.FC = () => {
  const [services, setServices] = useState<Service[]>([])
  const [loading, setLoading] = useState(true)
  const [modalOpen, setModalOpen] = useState(false)
  const [editing, setEditing] = useState<Service | null>(null)
  const [search, setSearch] = useState('')
  const [form] = Form.useForm()
  const serviceType = Form.useWatch('type', form)

  const load = () => {
    setLoading(true)
    window.api.services.getAll().then((data) => {
      setServices(data)
      setLoading(false)
    })
  }

  useEffect(() => { load() }, [])

  const handleSearch = () => {
    if (!search.trim()) {
      load()
      return
    }
    setLoading(true)
    window.api.services.search(search).then((data) => {
      setServices(data)
      setLoading(false)
    })
  }

  const openCreate = () => {
    setEditing(null)
    form.resetFields()
    form.setFieldValue('type', 'time_based')
    setModalOpen(true)
  }

  const openEdit = (service: Service) => {
    setEditing(service)
    form.setFieldsValue(service)
    setModalOpen(true)
  }

  const handleSave = async () => {
    const values = await form.validateFields()
    if (editing) {
      await window.api.services.update({ ...editing, ...values })
      message.success('Service updated')
    } else {
      await window.api.services.create(values)
      message.success('Service created')
    }
    setModalOpen(false)
    load()
  }

  const handleDelete = async (id: number) => {
    await window.api.services.delete(id)
    message.success('Service deleted')
    load()
  }

  const columns = [
    { title: 'Name', dataIndex: 'name', key: 'name', sorter: (a: Service, b: Service) => a.name.localeCompare(b.name) },
    {
      title: 'Type',
      dataIndex: 'type',
      key: 'type',
      render: (t: string) => (
        <Tag color={t === 'time_based' ? 'blue' : 'green'}>
          {t === 'time_based' ? 'Hourly / Daily' : 'Completion'}
        </Tag>
      ),
    },
    {
      title: 'Rate',
      key: 'rate',
      render: (_: unknown, r: Service) =>
        r.type === 'time_based'
          ? `H:₹${r.hourly_rate.toFixed(2)} / D:₹${r.daily_rate.toFixed(2)}`
          : `₹${r.completion_price.toFixed(2)}`,
    },
    { title: 'Category', dataIndex: 'category', key: 'category' },
    {
      title: 'Actions',
      key: 'actions',
      render: (_: unknown, r: Service) => (
        <Space>
          <Button type="link" icon={<EditOutlined />} onClick={() => openEdit(r)}>Edit</Button>
          <Popconfirm title="Delete this service?" onConfirm={() => handleDelete(r.id)}>
            <Button type="link" danger icon={<DeleteOutlined />}>Delete</Button>
          </Popconfirm>
        </Space>
      ),
    },
  ]

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 16 }}>
        <h2>Services</h2>
        <Space>
          <Input.Search
            placeholder="Search by name, description or category"
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            onSearch={handleSearch}
            style={{ width: 300 }}
          />
          <Button type="primary" icon={<PlusOutlined />} onClick={openCreate}>Add Service</Button>
        </Space>
      </div>
      <Table dataSource={services} columns={columns} rowKey="id" loading={loading} />

      <Modal
        title={editing ? 'Edit Service' : 'Add Service'}
        open={modalOpen}
        onOk={handleSave}
        onCancel={() => setModalOpen(false)}
        okText="Save"
        width={600}
      >
        <Form form={form} layout="vertical">
          <Form.Item name="type" label="Billing Type" rules={[{ required: true }]}>
            <Select>
              <Select.Option value="time_based">Hourly / Daily</Select.Option>
              <Select.Option value="completion">Charged on Completion</Select.Option>
            </Select>
          </Form.Item>
          <Form.Item name="name" label="Name" rules={[{ required: true, message: 'Please enter name' }]}>
            <Input />
          </Form.Item>
          <Form.Item name="description" label="Description"><Input.TextArea rows={2} /></Form.Item>
          {serviceType === 'completion' ? (
            <Form.Item name="completion_price" label="Completion Price" rules={[{ required: true }]}>
              <InputNumber min={0} prefix="₹" style={{ width: '100%' }} />
            </Form.Item>
          ) : (
            <Space style={{ width: '100%' }} size="large">
              <Form.Item name="hourly_rate" label="Hourly Rate" rules={[{ required: true }]}>
                <InputNumber min={0} prefix="₹" style={{ width: '100%' }} />
              </Form.Item>
              <Form.Item name="daily_rate" label="Daily Rate" rules={[{ required: true }]}>
                <InputNumber min={0} prefix="₹" style={{ width: '100%' }} />
              </Form.Item>
            </Space>
          )}
          <Form.Item name="category" label="Category">
            <Input />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}

export default Services
