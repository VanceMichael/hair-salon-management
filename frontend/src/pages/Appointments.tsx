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
  Grid,
  GridItem,
} from '@chakra-ui/react'
import { HiOutlinePlus } from 'react-icons/hi'
import { appointmentApi, serviceApi, stylistApi, customerApi } from '../services/api'
import type { Appointment, Service, Stylist, Customer } from '../types'
import { format, addDays, subDays } from 'date-fns'
import { zhCN } from 'date-fns/locale'

const statusColors: Record<string, string> = {
  pending: 'yellow',
  confirmed: 'blue',
  completed: 'green',
  cancelled: 'red',
  no_show: 'gray',
}

const statusLabels: Record<string, string> = {
  pending: '待确认',
  confirmed: '已确认',
  completed: '已完成',
  cancelled: '已取消',
  no_show: '未到店',
}

function Appointments() {
  const [appointments, setAppointments] = useState<Appointment[]>([])
  const [services, setServices] = useState<Service[]>([])
  const [stylists, setStylists] = useState<Stylist[]>([])
  const [customers, setCustomers] = useState<Customer[]>([])
  const [selectedDate, setSelectedDate] = useState(format(new Date(), 'yyyy-MM-dd'))
  const [loading, setLoading] = useState(true)
  const [formData, setFormData] = useState({
    customerId: '',
    stylistId: '',
    serviceId: '',
    appointmentDate: format(new Date(), 'yyyy-MM-dd'),
    startTime: '10:00',
    notes: '',
  })
  const [newCustomer, setNewCustomer] = useState({
    name: '',
    phone: '',
    email: '',
  })
  const [isNewCustomer, setIsNewCustomer] = useState(false)
  
  const { isOpen, onOpen, onClose } = useDisclosure()
  const toast = useToast()

  const fetchData = async () => {
    try {
      const [appointmentsRes, servicesRes, stylistsRes] = await Promise.all([
        appointmentApi.getAllByDate(selectedDate),
        serviceApi.getAll(),
        stylistApi.getAll(),
      ])
      
      setAppointments(appointmentsRes.data)
      setServices(servicesRes.data)
      setStylists(stylistsRes.data)
    } catch (error) {
      console.error('Failed to fetch data:', error)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    fetchData()
  }, [selectedDate])

  const handleCreateAppointment = async () => {
    try {
      let customerId = formData.customerId
      
      if (isNewCustomer) {
        const customerRes = await customerApi.create(newCustomer)
        customerId = customerRes.data.id
      }

      const service = services.find(s => s.id === formData.serviceId)
      
      await appointmentApi.create({
        customerId,
        stylistId: formData.stylistId,
        serviceId: formData.serviceId,
        appointmentDate: new Date(formData.appointmentDate).toISOString(),
        startTime: formData.startTime,
        notes: formData.notes,
      })

      toast({
        title: '预约创建成功',
        status: 'success',
        duration: 3000,
      })

      onClose()
      fetchData()
      
      setFormData({
        customerId: '',
        stylistId: '',
        serviceId: '',
        appointmentDate: format(new Date(), 'yyyy-MM-dd'),
        startTime: '10:00',
        notes: '',
      })
      setNewCustomer({ name: '', phone: '', email: '' })
      setIsNewCustomer(false)
    } catch (error: any) {
      toast({
        title: '创建失败',
        description: error.response?.data?.error || '未知错误',
        status: 'error',
        duration: 3000,
      })
    }
  }

  const handleUpdateStatus = async (id: string, status: string) => {
    try {
      await appointmentApi.updateStatus(id, status)
      toast({
        title: '状态更新成功',
        status: 'success',
        duration: 3000,
      })
      fetchData()
    } catch (error: any) {
      toast({
        title: '更新失败',
        description: error.response?.data?.error || '未知错误',
        status: 'error',
        duration: 3000,
      })
    }
  }

  const handleSearchCustomer = async (phone: string) => {
    if (phone.length >= 11) {
      try {
        const res = await customerApi.getByPhone(phone)
        setCustomers([res.data].filter(Boolean))
      } catch {
        setCustomers([])
      }
    }
  }

  const timeSlots = []
  for (let h = 9; h < 21; h++) {
    timeSlots.push(`${h.toString().padStart(2, '0')}:00`)
    timeSlots.push(`${h.toString().padStart(2, '0')}:30`)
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
        <HStack spacing={4}>
          <Button
            size="sm"
            onClick={() => setSelectedDate(format(subDays(new Date(selectedDate), 1), 'yyyy-MM-dd'))}
          >
            前一天
          </Button>
          <Heading size="md">
            {format(new Date(selectedDate), 'yyyy年MM月dd日 EEEE', { locale: zhCN })}
          </Heading>
          <Button
            size="sm"
            onClick={() => setSelectedDate(format(addDays(new Date(selectedDate), 1), 'yyyy-MM-dd'))}
          >
            后一天
          </Button>
        </HStack>
        <Button leftIcon={<HiOutlinePlus />} colorScheme="brand" onClick={onOpen}>
          新建预约
        </Button>
      </HStack>

      <Grid templateColumns={{ base: '1fr', md: 'repeat(4, 1fr)' }} gap={4}>
        {stylists.map((stylist) => (
          <GridItem key={stylist.id}>
            <Card>
              <CardBody>
                <VStack align="stretch" spacing={3}>
                  <HStack justify="space-between">
                    <Text fontWeight="semibold">{stylist.name}</Text>
                    <Badge colorScheme={stylist.isActive ? 'green' : 'gray'}>
                      {stylist.isActive ? '在线' : '休息'}
                    </Badge>
                  </HStack>
                  <Text fontSize="sm" color="gray.500">
                    {stylist.skillLevel === 'junior' ? '初级发型师' : 
                     stylist.skillLevel === 'intermediate' ? '中级发型师' :
                     stylist.skillLevel === 'senior' ? '高级发型师' : '技术总监'}
                  </Text>
                  <Divider />
                  <VStack align="stretch" spacing={2}>
                    {appointments
                      .filter((apt) => apt.stylistId === stylist.id)
                      .sort((a, b) => a.startTime.localeCompare(b.startTime))
                      .map((apt) => (
                        <Box
                          key={apt.id}
                          p={2}
                          bg={`${statusColors[apt.status]}.50`}
                          borderRadius="md"
                          borderLeft="4px"
                          borderLeftColor={apt.status === 'completed' ? 'green.500' : 
                                           apt.status === 'confirmed' ? 'blue.500' :
                                           apt.status === 'pending' ? 'yellow.500' : 'gray.300'}
                        >
                          <VStack align="start" spacing={0}>
                            <HStack justify="space-between" w="100%">
                              <Text fontSize="sm" fontWeight="medium">
                                {apt.startTime} - {apt.endTime}
                              </Text>
                              <Badge colorScheme={statusColors[apt.status]} fontSize="xs">
                                {statusLabels[apt.status]}
                              </Badge>
                            </HStack>
                            <Text fontSize="xs" color="gray.600">
                              {apt.customer?.name || '客户'}
                            </Text>
                            <Text fontSize="xs" color="gray.500">
                              {apt.service?.name} ¥{apt.totalPrice}
                            </Text>
                            {apt.status === 'pending' && (
                              <HStack mt={1} spacing={1}>
                                <Button
                                  size="xs"
                                  colorScheme="blue"
                                  onClick={() => handleUpdateStatus(apt.id, 'confirmed')}
                                >
                                  确认
                                </Button>
                                <Button
                                  size="xs"
                                  colorScheme="red"
                                  variant="ghost"
                                  onClick={() => handleUpdateStatus(apt.id, 'cancelled')}
                                >
                                  取消
                                </Button>
                              </HStack>
                            )}
                            {apt.status === 'confirmed' && (
                              <HStack mt={1} spacing={1}>
                                <Button
                                  size="xs"
                                  colorScheme="green"
                                  onClick={() => handleUpdateStatus(apt.id, 'completed')}
                                >
                                  完成
                                </Button>
                                <Button
                                  size="xs"
                                  colorScheme="gray"
                                  variant="ghost"
                                  onClick={() => handleUpdateStatus(apt.id, 'no_show')}
                                >
                                  未到
                                </Button>
                              </HStack>
                            )}
                          </VStack>
                        </Box>
                      ))}
                    {appointments.filter((apt) => apt.stylistId === stylist.id).length === 0 && (
                      <Text fontSize="sm" color="gray.400" textAlign="center" py={4}>
                        暂无预约
                      </Text>
                    )}
                  </VStack>
                </VStack>
              </CardBody>
            </Card>
          </GridItem>
        ))}
      </Grid>

      <Modal isOpen={isOpen} onClose={onClose} size="lg">
        <ModalOverlay />
        <ModalContent>
          <ModalHeader>新建预约</ModalHeader>
          <ModalCloseButton />
          <ModalBody>
            <VStack spacing={4}>
              <FormControl>
                <FormLabel>客户类型</FormLabel>
                <Select
                  value={isNewCustomer ? 'new' : 'existing'}
                  onChange={(e) => setIsNewCustomer(e.target.value === 'new')}
                >
                  <option value="existing">老客户</option>
                  <option value="new">新客户</option>
                </Select>
              </FormControl>

              {isNewCustomer ? (
                <>
                  <FormControl isRequired>
                    <FormLabel>客户姓名</FormLabel>
                    <Input
                      value={newCustomer.name}
                      onChange={(e) => setNewCustomer({ ...newCustomer, name: e.target.value })}
                      placeholder="请输入姓名"
                    />
                  </FormControl>
                  <FormControl isRequired>
                    <FormLabel>手机号码</FormLabel>
                    <Input
                      value={newCustomer.phone}
                      onChange={(e) => setNewCustomer({ ...newCustomer, phone: e.target.value })}
                      placeholder="请输入手机号"
                    />
                  </FormControl>
                  <FormControl>
                    <FormLabel>邮箱</FormLabel>
                    <Input
                      value={newCustomer.email}
                      onChange={(e) => setNewCustomer({ ...newCustomer, email: e.target.value })}
                      placeholder="请输入邮箱（可选）"
                    />
                  </FormControl>
                </>
              ) : (
                <FormControl isRequired>
                  <FormLabel>选择客户</FormLabel>
                  <Select
                    value={formData.customerId}
                    onChange={(e) => setFormData({ ...formData, customerId: e.target.value })}
                    placeholder="请选择客户"
                  >
                    {customers.map((c) => (
                      <option key={c.id} value={c.id}>
                        {c.name} - {c.phone}
                      </option>
                    ))}
                  </Select>
                  <Text fontSize="xs" color="gray.500" mt={1}>
                    提示：输入手机号搜索客户
                  </Text>
                  <Input
                    mt={2}
                    placeholder="输入手机号搜索"
                    onBlur={(e) => handleSearchCustomer(e.target.value)}
                  />
                </FormControl>
              )}

              <FormControl isRequired>
                <FormLabel>选择服务</FormLabel>
                <Select
                  value={formData.serviceId}
                  onChange={(e) => setFormData({ ...formData, serviceId: e.target.value })}
                  placeholder="请选择服务项目"
                >
                  {services.map((s) => (
                    <option key={s.id} value={s.id}>
                      {s.name} - ¥{s.price} ({s.duration}分钟)
                    </option>
                  ))}
                </Select>
              </FormControl>

              <FormControl isRequired>
                <FormLabel>选择发型师</FormLabel>
                <Select
                  value={formData.stylistId}
                  onChange={(e) => setFormData({ ...formData, stylistId: e.target.value })}
                  placeholder="请选择发型师"
                >
                  {stylists.filter(s => s.isActive).map((s) => (
                    <option key={s.id} value={s.id}>
                      {s.name}
                    </option>
                  ))}
                </Select>
              </FormControl>

              <HStack w="100%" spacing={4}>
                <FormControl isRequired flex={1}>
                  <FormLabel>预约日期</FormLabel>
                  <Input
                    type="date"
                    value={formData.appointmentDate}
                    onChange={(e) => setFormData({ ...formData, appointmentDate: e.target.value })}
                  />
                </FormControl>
                <FormControl isRequired flex={1}>
                  <FormLabel>开始时间</FormLabel>
                  <Select
                    value={formData.startTime}
                    onChange={(e) => setFormData({ ...formData, startTime: e.target.value })}
                  >
                    {timeSlots.map((time) => (
                      <option key={time} value={time}>
                        {time}
                      </option>
                    ))}
                  </Select>
                </FormControl>
              </HStack>

              <FormControl>
                <FormLabel>备注</FormLabel>
                <Textarea
                  value={formData.notes}
                  onChange={(e) => setFormData({ ...formData, notes: e.target.value })}
                  placeholder="请输入备注信息"
                  rows={3}
                />
              </FormControl>
            </VStack>
          </ModalBody>

          <ModalFooter>
            <Button variant="ghost" mr={3} onClick={onClose}>
              取消
            </Button>
            <Button colorScheme="brand" onClick={handleCreateAppointment}>
              确认预约
            </Button>
          </ModalFooter>
        </ModalContent>
      </Modal>
    </VStack>
  )
}

export default Appointments
