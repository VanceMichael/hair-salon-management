import { useState, useEffect } from 'react'
import {
  Box,
  VStack,
  HStack,
  Card,
  CardBody,
  Heading,
  Text,
  Button,
  Modal,
  ModalOverlay,
  ModalContent,
  ModalHeader,
  ModalFooter,
  ModalBody,
  ModalCloseButton,
  useDisclosure,
  FormControl,
  FormLabel,
  Select,
  Input,
  Textarea,
  Badge,
  Divider,
  Spinner,
  Center,
  useToast,
  SimpleGrid,
  Tag,
  TagLabel,
  Icon,
  Table,
  Thead,
  Tbody,
  Tr,
  Th,
  Td,
  TableContainer,
} from '@chakra-ui/react'
import { HiOutlinePlus, HiOutlineUser, HiOutlinePhone } from 'react-icons/hi'
import { customerApi } from '../services/api'
import type { Customer, MembershipCard } from '../types'

const genderLabels: Record<string, string> = {
  male: '男',
  female: '女',
  other: '其他',
}

function Customers() {
  const [customers, setCustomers] = useState<Customer[]>([])
  const [loading, setLoading] = useState(true)
  const [searchKeyword, setSearchKeyword] = useState('')
  const [formData, setFormData] = useState({
    name: '',
    phone: '',
    email: '',
    gender: '',
    notes: '',
  })
  const [editingCustomer, setEditingCustomer] = useState<Customer | null>(null)
  
  const { isOpen, onOpen, onClose } = useDisclosure()
  const toast = useToast()

  const fetchData = async () => {
    try {
      let res
      if (searchKeyword.trim()) {
        res = await customerApi.search(searchKeyword.trim())
      } else {
        res = await customerApi.getAll()
      }
      setCustomers(res.data)
    } catch (error) {
      console.error('Failed to fetch data:', error)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    const timer = setTimeout(() => {
      fetchData()
    }, 300)
    return () => clearTimeout(timer)
  }, [searchKeyword])

  const validatePhone = (phone: string): boolean => {
    const phoneRegex = /^[\d\-+ ]{11,15}$/
    return phoneRegex.test(phone)
  }

  const openCreateModal = () => {
    setEditingCustomer(null)
    setFormData({
      name: '',
      phone: '',
      email: '',
      gender: '',
      notes: '',
    })
    onOpen()
  }

  const openEditModal = (customer: Customer) => {
    setEditingCustomer(customer)
    setFormData({
      name: customer.name,
      phone: customer.phone,
      email: customer.email || '',
      gender: customer.gender || '',
      notes: customer.notes || '',
    })
    onOpen()
  }

  const handleSave = async () => {
    if (!formData.name.trim()) {
      toast({
        title: '请输入姓名',
        status: 'error',
        duration: 3000,
      })
      return
    }
    if (!formData.phone.trim()) {
      toast({
        title: '请输入手机号',
        status: 'error',
        duration: 3000,
      })
      return
    }
    if (!validatePhone(formData.phone)) {
      toast({
        title: '手机号格式不正确',
        description: '请输入11-15位数字，可包含-、+、空格',
        status: 'error',
        duration: 3000,
      })
      return
    }

    try {
      if (editingCustomer) {
        await customerApi.update(editingCustomer.id, formData as any)
        toast({
          title: '更新成功',
          status: 'success',
          duration: 3000,
        })
      } else {
        await customerApi.create(formData as any)
        toast({
          title: '创建成功',
          status: 'success',
          duration: 3000,
        })
      }

      onClose()
      fetchData()
    } catch (error: any) {
      toast({
        title: editingCustomer ? '更新失败' : '创建失败',
        description: error.response?.data?.error || '未知错误',
        status: 'error',
        duration: 3000,
      })
    }
  }

  const handleDelete = async (customer: Customer) => {
    if (!confirm('确定要删除该客户吗？')) return

    try {
      await customerApi.delete(customer.id)
      toast({
        title: '删除成功',
        status: 'success',
        duration: 3000,
      })
      fetchData()
    } catch (error: any) {
      toast({
        title: '删除失败',
        description: error.response?.data?.error || '未知错误',
        status: 'error',
        duration: 3000,
      })
    }
  }

  if (loading) {
    return (
      <Center h="60vh">
        <Spinner size="xl" color="brand.500" />
      </Center>
    )
  }

  return (
    <VStack spacing={6} align="stretch">
      <HStack justify="space-between">
        <Heading size="md">客户管理</Heading>
        <HStack spacing={4}>
          <Input
            placeholder="搜索客户（姓名、电话、邮箱）"
            value={searchKeyword}
            onChange={(e) => setSearchKeyword(e.target.value)}
            w="300px"
          />
          <Button leftIcon={<HiOutlinePlus />} colorScheme="brand" onClick={openCreateModal}>
            新增客户
          </Button>
        </HStack>
      </HStack>

      <TableContainer>
        <Table variant="simple">
          <Thead>
            <Tr>
              <Th>姓名</Th>
              <Th>手机号</Th>
              <Th>邮箱</Th>
              <Th>性别</Th>
              <Th>会员卡</Th>
              <Th>备注</Th>
              <Th>操作</Th>
            </Tr>
          </Thead>
          <Tbody>
            {customers.map((customer) => (
              <Tr key={customer.id}>
                <Td fontWeight="medium">
                  <HStack>
                    <Icon as={HiOutlineUser} color="gray.500" />
                    <Text>{customer.name}</Text>
                  </HStack>
                </Td>
                <Td>
                  <HStack>
                    <Icon as={HiOutlinePhone} color="gray.500" />
                    <Text>{customer.phone}</Text>
                  </HStack>
                </Td>
                <Td>{customer.email || '-'}</Td>
                <Td>
                  {customer.gender ? (
                    <Badge colorScheme={customer.gender === 'male' ? 'blue' : 'pink'}>
                      {genderLabels[customer.gender] || customer.gender}
                    </Badge>
                  ) : (
                    '-'
                  )}
                </Td>
                <Td>
                  {customer.membershipCards && customer.membershipCards.length > 0 ? (
                    <VStack align="start" spacing={1}>
                      {customer.membershipCards.map((card: MembershipCard) => (
                        <Tag key={card.id} size="sm" colorScheme={card.status === 'active' ? 'green' : 'gray'}>
                          <TagLabel>
                            {card.cardType}: ¥{card.balance.toFixed(2)}
                          </TagLabel>
                        </Tag>
                      ))}
                    </VStack>
                  ) : (
                    <Text color="gray.400">无</Text>
                  )}
                </Td>
                <Td maxW="200px">
                  <Text noOfLines={1} color="gray.500" fontSize="sm">
                    {customer.notes || '-'}
                  </Text>
                </Td>
                <Td>
                  <HStack spacing={2}>
                    <Button
                      size="sm"
                      variant="ghost"
                      onClick={() => openEditModal(customer)}
                    >
                      编辑
                    </Button>
                    <Button
                      size="sm"
                      variant="ghost"
                      colorScheme="red"
                      onClick={() => handleDelete(customer)}
                    >
                      删除
                    </Button>
                  </HStack>
                </Td>
              </Tr>
            ))}
          </Tbody>
        </Table>
      </TableContainer>

      {customers.length === 0 && (
        <Center py={12}>
          <VStack spacing={2}>
            <Icon as={HiOutlineUser} boxSize={12} color="gray.300" />
            <Text color="gray.500">暂无客户数据</Text>
            <Button size="sm" colorScheme="brand" onClick={openCreateModal}>
              新增第一个客户
            </Button>
          </VStack>
        </Center>
      )}

      <Modal isOpen={isOpen} onClose={onClose} size="lg">
        <ModalOverlay />
        <ModalContent>
          <ModalHeader>{editingCustomer ? '编辑客户' : '新增客户'}</ModalHeader>
          <ModalCloseButton />
          <ModalBody>
            <VStack spacing={4}>
              <FormControl isRequired>
                <FormLabel>姓名</FormLabel>
                <Input
                  value={formData.name}
                  onChange={(e) => setFormData({ ...formData, name: e.target.value })}
                  placeholder="请输入姓名"
                />
              </FormControl>
              <FormControl isRequired>
                <FormLabel>手机号</FormLabel>
                <Input
                  value={formData.phone}
                  onChange={(e) => setFormData({ ...formData, phone: e.target.value })}
                  placeholder="请输入手机号"
                />
              </FormControl>
              <FormControl>
                <FormLabel>邮箱</FormLabel>
                <Input
                  value={formData.email}
                  onChange={(e) => setFormData({ ...formData, email: e.target.value })}
                  placeholder="请输入邮箱（可选）"
                />
              </FormControl>
              <FormControl>
                <FormLabel>性别</FormLabel>
                <Select
                  value={formData.gender}
                  onChange={(e) => setFormData({ ...formData, gender: e.target.value })}
                  placeholder="请选择性别（可选）"
                >
                  <option value="male">男</option>
                  <option value="female">女</option>
                  <option value="other">其他</option>
                </Select>
              </FormControl>
              <FormControl>
                <FormLabel>备注</FormLabel>
                <Textarea
                  value={formData.notes}
                  onChange={(e) => setFormData({ ...formData, notes: e.target.value })}
                  placeholder="请输入备注（可选）"
                  rows={3}
                />
              </FormControl>
            </VStack>
          </ModalBody>
          <ModalFooter>
            <Button variant="ghost" mr={3} onClick={onClose}>
              取消
            </Button>
            <Button colorScheme="brand" onClick={handleSave}>
              {editingCustomer ? '保存' : '创建'}
            </Button>
          </ModalFooter>
        </ModalContent>
      </Modal>
    </VStack>
  )
}

export default Customers
