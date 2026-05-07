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
  Avatar,
  Tag,
  TagLabel,
  Table,
  Thead,
  Tbody,
  Tr,
  Th,
  Td,
  TableContainer,
} from '@chakra-ui/react'
import { HiOutlinePlus, HiOutlineShoppingBag, HiOutlineCurrencyDollar, HiOutlineCube } from 'react-icons/hi'
import { productApi, salesApi, customerApi, stylistApi } from '../services/api'
import type { Product, SalesOrder, Customer, Stylist } from '../types'
import { format } from 'date-fns'

function Products() {
  const [products, setProducts] = useState<Product[]>([])
  const [orders, setOrders] = useState<SalesOrder[]>([])
  const [customers, setCustomers] = useState<Customer[]>([])
  const [stylists, setStylists] = useState<Stylist[]>([])
  const [loading, setLoading] = useState(true)
  const [activeTab, setActiveTab] = useState<'products' | 'orders'>('products')
  const [formData, setFormData] = useState({
    name: '',
    category: '洗发水',
    brand: '',
    description: '',
    sku: '',
    costPrice: 0,
    sellPrice: 0,
    stock: 0,
    minStock: 10,
    maxStock: 100,
  })
  const [orderForm, setOrderForm] = useState<{
    customerId: string
    stylistId: string
    paymentMethod: string
    notes: string
    items: { productId: string; quantity: number }[]
  }>({
    customerId: '',
    stylistId: '',
    paymentMethod: '现金',
    notes: '',
    items: [],
  })
  
  const { isOpen, onOpen, onClose } = useDisclosure()
  const { isOpen: isOrderOpen, onOpen: onOrderOpen, onClose: onOrderClose } = useDisclosure()
  const toast = useToast()

  const fetchData = async () => {
    try {
      const [productsRes, ordersRes, customersRes, stylistsRes] = await Promise.all([
        productApi.getAll(),
        salesApi.getAll(),
        customerApi.getAll(),
        stylistApi.getAll(),
      ])
      
      setProducts(productsRes.data)
      setOrders(ordersRes.data)
      setCustomers(customersRes.data)
      setStylists(stylistsRes.data)
    } catch (error) {
      console.error('Failed to fetch data:', error)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    fetchData()
  }, [])

  const handleCreateProduct = async () => {
    try {
      await productApi.create({
        ...formData,
        isActive: true,
      })

      toast({
        title: '产品创建成功',
        status: 'success',
        duration: 3000,
      })

      onClose()
      fetchData()
      setFormData({
        name: '',
        category: '洗发水',
        brand: '',
        description: '',
        sku: '',
        costPrice: 0,
        sellPrice: 0,
        stock: 0,
        minStock: 10,
        maxStock: 100,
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

  const handleCreateOrder = async () => {
    try {
      const orderItems = orderForm.items.map((item) => {
        const product = products.find((p) => p.id === item.productId)
        return {
          productId: item.productId,
          quantity: item.quantity,
          unitPrice: product?.sellPrice || 0,
          subtotal: (product?.sellPrice || 0) * item.quantity,
        }
      })

      const totalAmount = orderItems.reduce((sum, item) => sum + item.subtotal, 0)

      await salesApi.create({
        customerId: orderForm.customerId || undefined,
        stylistId: orderForm.stylistId || undefined,
        paymentMethod: orderForm.paymentMethod,
        notes: orderForm.notes,
        totalAmount,
        discount: 0,
        finalAmount: totalAmount,
        items: orderItems as any,
      })

      toast({
        title: '订单创建成功',
        status: 'success',
        duration: 3000,
      })

      onOrderClose()
      fetchData()
      setOrderForm({
        customerId: '',
        stylistId: '',
        paymentMethod: '现金',
        notes: '',
        items: [],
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

  const addOrderItem = () => {
    setOrderForm({
      ...orderForm,
      items: [...orderForm.items, { productId: products[0]?.id || '', quantity: 1 }],
    })
  }

  const removeOrderItem = (index: number) => {
    const newItems = [...orderForm.items]
    newItems.splice(index, 1)
    setOrderForm({ ...orderForm, items: newItems })
  }

  const updateOrderItem = (index: number, field: string, value: any) => {
    const newItems = [...orderForm.items]
    newItems[index] = { ...newItems[index], [field]: value }
    setOrderForm({ ...orderForm, items: newItems })
  }

  const lowStockProducts = products.filter((p) => p.stock <= p.minStock)

  const calculateOrderTotal = () => {
    return orderForm.items.reduce((sum, item) => {
      const product = products.find((p) => p.id === item.productId)
      return sum + (product?.sellPrice || 0) * item.quantity
    }, 0)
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
            variant={activeTab === 'products' ? 'solid' : 'ghost'}
            colorScheme={activeTab === 'products' ? 'brand' : 'gray'}
            onClick={() => setActiveTab('products')}
          >
            产品库存
          </Button>
          <Button
            variant={activeTab === 'orders' ? 'solid' : 'ghost'}
            colorScheme={activeTab === 'orders' ? 'brand' : 'gray'}
            onClick={() => setActiveTab('orders')}
          >
            销售订单
          </Button>
        </HStack>
        <HStack spacing={2}>
          {activeTab === 'products' && (
            <Button leftIcon={<HiOutlinePlus />} colorScheme="brand" onClick={onOpen}>
              新增产品
            </Button>
          )}
          {activeTab === 'orders' && (
            <Button leftIcon={<HiOutlinePlus />} colorScheme="brand" onClick={onOrderOpen}>
              新建订单
            </Button>
          )}
        </HStack>
      </HStack>

      {lowStockProducts.length > 0 && activeTab === 'products' && (
        <Card bg="orange.50" border="1px" borderColor="orange.200">
          <CardBody>
            <HStack>
              <Badge colorScheme="orange" fontSize="md">
                库存预警
              </Badge>
              <Text color="orange.700">
                有 {lowStockProducts.length} 个产品库存不足
              </Text>
              {lowStockProducts.map((p) => (
                <Tag key={p.id} size="sm" colorScheme="orange">
                  <TagLabel>{p.name}: {p.stock}件</TagLabel>
                </Tag>
              ))}
            </HStack>
          </CardBody>
        </Card>
      )}

      {activeTab === 'products' ? (
        <SimpleGrid columns={{ base: 1, md: 2, lg: 3, xl: 4 }} spacing={4}>
          {products.map((product) => (
            <Card key={product.id} opacity={product.isActive ? 1 : 0.6}>
              <CardBody>
                <VStack align="stretch" spacing={3}>
                  <HStack justify="space-between">
                    <VStack align="start" spacing={0}>
                      <Text fontWeight="semibold">{product.name}</Text>
                      {product.brand && (
                        <Text fontSize="xs" color="gray.500">
                          {product.brand}
                        </Text>
                      )}
                    </VStack>
                    <Badge
                      colorScheme={product.stock <= product.minStock ? 'orange' : 'green'}
                    >
                      库存: {product.stock}
                    </Badge>
                  </HStack>

                  <HStack>
                    <Tag size="sm" colorScheme="blue">
                      <TagLabel>{product.category}</TagLabel>
                    </Tag>
                    {product.sku && (
                      <Text fontSize="xs" color="gray.500" fontFamily="monospace">
                        SKU: {product.sku}
                      </Text>
                    )}
                  </HStack>

                  <Divider />

                  <HStack justify="space-between">
                    <VStack align="start" spacing={0}>
                      <Text fontSize="xs" color="gray.500">
                        成本价
                      </Text>
                      <Text fontSize="sm" color="gray.600">
                        ¥{product.costPrice.toFixed(2)}
                      </Text>
                    </VStack>
                    <VStack align="end" spacing={0}>
                      <Text fontSize="xs" color="gray.500">
                        售价
                      </Text>
                      <Text fontSize="lg" fontWeight="bold" color="brand.600">
                        ¥{product.sellPrice.toFixed(2)}
                      </Text>
                    </VStack>
                  </HStack>

                  <HStack justify="space-between">
                    <Text fontSize="xs" color="gray.500">
                      安全库存: {product.minStock} - {product.maxStock}
                    </Text>
                  </HStack>
                </VStack>
              </CardBody>
            </Card>
          ))}
        </SimpleGrid>
      ) : (
        <TableContainer>
          <Table variant="simple">
            <Thead>
              <Tr>
                <Th>订单号</Th>
                <Th>时间</Th>
                <Th>客户</Th>
                <Th>发型师</Th>
                <Th>支付方式</Th>
                <Th>金额</Th>
              </Tr>
            </Thead>
            <Tbody>
              {orders.map((order) => (
                <Tr key={order.id}>
                  <Td fontFamily="monospace" fontSize="sm">
                    {order.orderNumber}
                  </Td>
                  <Td>{format(new Date(order.createdAt), 'yyyy-MM-dd HH:mm')}</Td>
                  <Td>{order.customerId ? '有客户' : '散客'}</Td>
                  <Td>{order.stylistId ? '有推荐' : '无'}</Td>
                  <Td>{order.paymentMethod}</Td>
                  <Td fontWeight="bold" color="brand.600">
                    ¥{order.finalAmount.toFixed(2)}
                  </Td>
                </Tr>
              ))}
            </Tbody>
          </Table>
          {orders.length === 0 && (
            <Center py={8}>
              <Text color="gray.500">暂无订单</Text>
            </Center>
          )}
        </TableContainer>
      )}

      <Modal isOpen={isOpen} onClose={onClose} size="lg">
        <ModalOverlay />
        <ModalContent>
          <ModalHeader>新增产品</ModalHeader>
          <ModalCloseButton />
          <ModalBody>
            <VStack spacing={4}>
              <FormControl isRequired>
                <FormLabel>产品名称</FormLabel>
                <Input
                  value={formData.name}
                  onChange={(e) => setFormData({ ...formData, name: e.target.value })}
                  placeholder="请输入产品名称"
                />
              </FormControl>
              <HStack w="100%" spacing={4}>
                <FormControl flex={1}>
                  <FormLabel>分类</FormLabel>
                  <Select
                    value={formData.category}
                    onChange={(e) => setFormData({ ...formData, category: e.target.value })}
                  >
                    <option value="洗发水">洗发水</option>
                    <option value="护发素">护发素</option>
                    <option value="发膜">发膜</option>
                    <option value="染发剂">染发剂</option>
                    <option value="烫发剂">烫发剂</option>
                    <option value="造型品">造型品</option>
                    <option value="工具">工具</option>
                    <option value="其他">其他</option>
                  </Select>
                </FormControl>
                <FormControl flex={1}>
                  <FormLabel>品牌</FormLabel>
                  <Input
                    value={formData.brand}
                    onChange={(e) => setFormData({ ...formData, brand: e.target.value })}
                    placeholder="请输入品牌"
                  />
                </FormControl>
              </HStack>
              <HStack w="100%" spacing={4}>
                <FormControl flex={1}>
                  <FormLabel>SKU</FormLabel>
                  <Input
                    value={formData.sku}
                    onChange={(e) => setFormData({ ...formData, sku: e.target.value })}
                    placeholder="请输入SKU"
                  />
                </FormControl>
              </HStack>
              <HStack w="100%" spacing={4}>
                <FormControl flex={1} isRequired>
                  <FormLabel>成本价</FormLabel>
                  <NumberInput
                    value={formData.costPrice}
                    onChange={(valueString) =>
                      setFormData({ ...formData, costPrice: parseFloat(valueString) || 0 })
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
                <FormControl flex={1} isRequired>
                  <FormLabel>售价</FormLabel>
                  <NumberInput
                    value={formData.sellPrice}
                    onChange={(valueString) =>
                      setFormData({ ...formData, sellPrice: parseFloat(valueString) || 0 })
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
              </HStack>
              <HStack w="100%" spacing={4}>
                <FormControl flex={1} isRequired>
                  <FormLabel>库存数量</FormLabel>
                  <NumberInput
                    value={formData.stock}
                    onChange={(valueString) =>
                      setFormData({ ...formData, stock: parseInt(valueString) || 0 })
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
                <FormControl flex={1}>
                  <FormLabel>最低库存预警</FormLabel>
                  <NumberInput
                    value={formData.minStock}
                    onChange={(valueString) =>
                      setFormData({ ...formData, minStock: parseInt(valueString) || 0 })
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
              </HStack>
              <FormControl>
                <FormLabel>产品描述</FormLabel>
                <Textarea
                  value={formData.description}
                  onChange={(e) => setFormData({ ...formData, description: e.target.value })}
                  placeholder="请输入产品描述"
                  rows={2}
                />
              </FormControl>
            </VStack>
          </ModalBody>
          <ModalFooter>
            <Button variant="ghost" mr={3} onClick={onClose}>
              取消
            </Button>
            <Button colorScheme="brand" onClick={handleCreateProduct}>
              保存
            </Button>
          </ModalFooter>
        </ModalContent>
      </Modal>

      <Modal isOpen={isOrderOpen} onClose={onOrderClose} size="xl">
        <ModalOverlay />
        <ModalContent>
          <ModalHeader>新建销售订单</ModalHeader>
          <ModalCloseButton />
          <ModalBody>
            <VStack spacing={4} align="stretch">
              <HStack w="100%" spacing={4}>
                <FormControl flex={1}>
                  <FormLabel>客户（可选）</FormLabel>
                  <Select
                    value={orderForm.customerId}
                    onChange={(e) => setOrderForm({ ...orderForm, customerId: e.target.value })}
                    placeholder="选择客户"
                  >
                    {customers.map((c) => (
                      <option key={c.id} value={c.id}>
                        {c.name} - {c.phone}
                      </option>
                    ))}
                  </Select>
                </FormControl>
                <FormControl flex={1}>
                  <FormLabel>推荐发型师（可选）</FormLabel>
                  <Select
                    value={orderForm.stylistId}
                    onChange={(e) => setOrderForm({ ...orderForm, stylistId: e.target.value })}
                    placeholder="选择发型师"
                  >
                    {stylists.map((s) => (
                      <option key={s.id} value={s.id}>
                        {s.name}
                      </option>
                    ))}
                  </Select>
                </FormControl>
              </HStack>
              <FormControl>
                <FormLabel>支付方式</FormLabel>
                <Select
                  value={orderForm.paymentMethod}
                  onChange={(e) => setOrderForm({ ...orderForm, paymentMethod: e.target.value })}
                >
                  <option value="现金">现金</option>
                  <option value="微信">微信</option>
                  <option value="支付宝">支付宝</option>
                  <option value="刷卡">刷卡</option>
                  <option value="会员卡">会员卡</option>
                </Select>
              </FormControl>

              <Divider />

              <HStack justify="space-between">
                <Text fontWeight="semibold">销售商品</Text>
                <Button size="sm" leftIcon={<HiOutlinePlus />} onClick={addOrderItem}>
                  添加商品
                </Button>
              </HStack>

              <VStack spacing={3} align="stretch">
                {orderForm.items.map((item, index) => {
                  const product = products.find((p) => p.id === item.productId)
                  return (
                    <HStack key={index} w="100%" spacing={2}>
                      <FormControl flex={2}>
                        <Select
                          value={item.productId}
                          onChange={(e) => updateOrderItem(index, 'productId', e.target.value)}
                          placeholder="选择产品"
                        >
                          {products.map((p) => (
                            <option key={p.id} value={p.id}>
                              {p.name} - ¥{p.sellPrice}
                            </option>
                          ))}
                        </Select>
                      </FormControl>
                      <FormControl w="120px">
                        <NumberInput
                          value={item.quantity}
                          onChange={(valueString) =>
                            updateOrderItem(index, 'quantity', parseInt(valueString) || 1)
                          }
                          min={1}
                        >
                          <NumberInputField />
                          <NumberInputStepper>
                            <NumberIncrementStepper />
                            <NumberDecrementStepper />
                          </NumberInputStepper>
                        </NumberInput>
                      </FormControl>
                      <Text w="100px" textAlign="right" fontWeight="medium">
                        ¥{((product?.sellPrice || 0) * item.quantity).toFixed(2)}
                      </Text>
                      <Button
                        size="sm"
                        variant="ghost"
                        colorScheme="red"
                        onClick={() => removeOrderItem(index)}
                      >
                        删除
                      </Button>
                    </HStack>
                  )
                })}
              </VStack>

              <Divider />

              <HStack justify="flex-end">
                <VStack align="end" spacing={1}>
                  <Text>
                    订单金额:{' '}
                    <Text as="span" fontSize="xl" fontWeight="bold" color="brand.600">
                      ¥{calculateOrderTotal().toFixed(2)}
                    </Text>
                  </Text>
                </VStack>
              </HStack>

              <FormControl>
                <FormLabel>备注</FormLabel>
                <Textarea
                  value={orderForm.notes}
                  onChange={(e) => setOrderForm({ ...orderForm, notes: e.target.value })}
                  placeholder="请输入备注"
                  rows={2}
                />
              </FormControl>
            </VStack>
          </ModalBody>
          <ModalFooter>
            <Button variant="ghost" mr={3} onClick={onOrderClose}>
              取消
            </Button>
            <Button colorScheme="brand" onClick={handleCreateOrder}>
              创建订单
            </Button>
          </ModalFooter>
        </ModalContent>
      </Modal>
    </VStack>
  )
}

export default Products
