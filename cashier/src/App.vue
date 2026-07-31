<script setup>

</script>

<template>
  <CashierLayout staff-name="Trần Thu Ngân" @logout="handleLogout">
    <RouterView />
  </CashierLayout>

  <OrderEditModal
    v-model="editingOrder"
    :products="products"
    :on-save-order="saveOrderChanges"
    @saved="handleOrderUpdated"
  />
</template>
