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
  NumberInput,
  NumberInputField,
  NumberInputStepper,
  NumberIncrementStepper,
  NumberDecrementStepper,
} from '@chakra-ui/react'
import { HiOutlinePlus, HiOutlineClock, HiOutlineCurrencyDollar } from 'react-icons/hi'
import { serviceApi } from '../services/api'
import type { Service } from '../types'

const categoryLabels: Record<string, string> = {
  wash_cut_blow: '洗剪吹',
  perm_dye: '烫染',
  treatment: '护理',
}

const categoryColors: Record<string, string> = {
  wash_cut_blow: 'blue',
  perm_dye: 'purple',
  treatment: 'green',
}

function Services() {
  const [services, setServices] = useState<Service[]>([])
  const [loading, setLoading] = useState(true)
  const [formData, setFormData] = useState({
    name: '',
    category: 'wash_cut_blow',
    description: '',
    price: 0,
    duration: 30,
    sortOrder: 0,
  })
  
  const { isOpen, onOpen, onClose } = useDisclosure()
  const toast = useToast()

  const fetchData = async () => {
    try {
      const res = await serviceApi.getAll(false)
      setServices(res.data)
    } catch (error) {
      console.error('Failed to fetch data:', error)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    fetchData()
  }, [])

  const handleCreate = async () => {
    try {
      await serviceApi.create({
        ...formData as any,
        isActive: true,
      })

      toast({
        title: '创建成功',
        status: 'success',
        duration: 3000,
      })

      onClose()
      fetchData()
      setFormData({
        name: '',
        category: 'wash_cut_blow',
        description: '',
        price: 0,
        duration: 30,
        sortOrder: 0,
      })
    } catch (error: any) {
      toast({
        title: '创建失败',
        description: error.response?.data?.error || '未知错误',
        status: 'error',
        duration: 3000,
      })
    }
  }

  const handleToggleActive = async (service: Service) => {
    try {
      await serviceApi.update(service.id, { isActive: !service.isActive })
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

  const groupedServices = services.reduce((acc, service) => {
    if (!acc[service.category]) {
      acc[service.category] = []
    }
    acc[service.category].push(service)
    return acc
  }, {} as Record<string, Service[]>)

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
        <Heading size="md">服务项目管理</Heading>
        <Button leftIcon={<HiOutlinePlus />} colorScheme="brand" onClick={onOpen}>
          新增服务
        </Button>
      </HStack>

      {Object.entries(groupedServices).map(([category, categoryServices]) => (
        <Box key={category}>
          <HStack mb={4} align="center">
            <Badge colorScheme={categoryColors[category]} fontSize="md" px={3} py={1}>
              {categoryLabels[category]}
            </Badge>
            <Text fontSize="sm" color="gray.500">
              共 {categoryServices.length} 个服务
            </Text>
          </HStack>

          <SimpleGrid columns={{ base: 1, md: 2, lg: 3 }} spacing={4}>
            {categoryServices
              .sort((a, b) => a.sortOrder - b.sortOrder)
              .map((service) => (
                <Card key={service.id} opacity={service.isActive ? 1 : 0.6}>
                  <CardBody>
                    <VStack align="stretch" spacing={3}>
                      <HStack justify="space-between">
                        <Text fontWeight="semibold" fontSize="lg">
                          {service.name}
                        </Text>
                        <Badge colorScheme={service.isActive ? 'green' : 'gray'}>
                          {service.isActive ? '启用' : '禁用'}
                        </Badge>
                      </HStack>

                      {service.description && (
                        <Text fontSize="sm" color="gray.500">
                          {service.description}
                        </Text>
                      )}

                      <Divider />

                      <HStack justify="space-between">
                        <HStack>
                          <HiOutlineClock style={{ color: '#6b7280' }} />
                          <Text fontSize="sm" color="gray.600">
                            {service.duration} 分钟
                          </Text>
                        </HStack>
                        <HStack>
                          <HiOutlineCurrencyDollar style={{ color: '#10b981' }} />
                          <Text fontSize="lg" fontWeight="bold" color="brand.600">
                            ¥{service.price}
                          </Text>
                        </HStack>
                      </HStack>

                      <HStack justify="flex-end">
                        <Button
                          size="sm"
                          variant="ghost"
                          colorScheme={service.isActive ? 'red' : 'green'}
                          onClick={() => handleToggleActive(service)}
                        >
                          {service.isActive ? '禁用' : '启用'}
                        </Button>
                      </HStack>
                    </VStack>
                  </CardBody>
                </Card>
              ))}
          </SimpleGrid>
        </Box>
      ))}

      <Modal isOpen={isOpen} onClose={onClose} size="lg">
        <ModalOverlay />
        <ModalContent>
          <ModalHeader>新增服务项目</ModalHeader>
          <ModalCloseButton />
          <ModalBody>
            <VStack spacing={4}>
              <FormControl isRequired>
                <FormLabel>服务名称</FormLabel>
                <Input
                  value={formData.name}
                  onChange={(e) => setFormData({ ...formData, name: e.target.value })}
                  placeholder="请输入服务名称"
                />
              </FormControl>
              <FormControl isRequired>
                <FormLabel>服务分类</FormLabel>
                <Select
                  value={formData.category}
                  onChange={(e) => setFormData({ ...formData, category: e.target.value })}
                >
                  <option value="wash_cut_blow">洗剪吹</option>
                  <option value="perm_dye">烫染</option>
                  <option value="treatment">护理</option>
                </Select>
              </FormControl>
              <HStack w="100%" spacing={4}>
                <FormControl isRequired flex={1}>
                  <FormLabel>价格</FormLabel>
                  <NumberInput
                    value={formData.price}
                    onChange={(valueString) =>
                      setFormData({ ...formData, price: parseFloat(valueString) || 0 })
                    }
                    min={0}
                    precision={2}
                  >
                    <NumberInputField />
                    <NumberInputStepper>
                      <NumberIncrementStepper />
                      <NumberDecrementStepper />
                    </NumberInputStepper>
                  </NumberInput>
                </FormControl>
                <FormControl isRequired flex={1}>
                  <FormLabel>时长（分钟）</FormLabel>
                  <NumberInput
                    value={formData.duration}
                    onChange={(valueString) =>
                      setFormData({ ...formData, duration: parseInt(valueString) || 0 })
                    }
                    min={0}
                    step={15}
                  >
                    <NumberInputField />
                    <NumberInputStepper>
                      <NumberIncrementStepper />
                      <NumberDecrementStepper />
                    </NumberInputStepper>
                  </NumberInput>
                </FormControl>
              </HStack>
              <FormControl>
                <FormLabel>排序</FormLabel>
                <NumberInput
                  value={formData.sortOrder}
                  onChange={(valueString) =>
                    setFormData({ ...formData, sortOrder: parseInt(valueString) || 0 })
                  }
                  min={0}
                >
                  <NumberInputField />
                  <NumberInputStepper>
                    <NumberIncrementStepper />
                    <NumberDecrementStepper />
                  </NumberInputStepper>
                </NumberInput>
              </FormControl>
              <FormControl>
                <FormLabel>服务描述</FormLabel>
                <Textarea
                  value={formData.description}
                  onChange={(e) => setFormData({ ...formData, description: e.target.value })}
                  placeholder="请输入服务描述"
                  rows={3}
                />
              </FormControl>
            </VStack>
          </ModalBody>
          <ModalFooter>
            <Button variant="ghost" mr={3} onClick={onClose}>
              取消
            </Button>
            <Button colorScheme="brand" onClick={handleCreate}>
              保存
            </Button>
          </ModalFooter>
        </ModalContent>
      </Modal>
    </VStack>
  )
}

export default Services
