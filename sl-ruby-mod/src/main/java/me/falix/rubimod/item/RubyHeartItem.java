package me.falix.rubimod.item;

import net.minecraft.world.effect.MobEffectInstance;
import net.minecraft.world.effect.MobEffects;
import net.minecraft.world.entity.LivingEntity;
import net.minecraft.world.entity.player.Player;
import net.minecraft.world.item.Item;
import net.minecraft.world.item.ItemStack;
import net.minecraft.world.item.UseAnim;
import net.minecraft.world.level.Level;

public class RubyHeartItem extends Item {

    public RubyHeartItem(Properties properties) {
        super(properties);
    }

    // The honey bottle's glass bottle is already returned by the crafting grid
    // (honey bottle has a crafting remainder), so consuming the heart must not
    // hand out another bottle.
    @Override
    public ItemStack finishUsingItem(ItemStack stack, Level level, LivingEntity entity) {
        ItemStack result = super.finishUsingItem(stack, level, entity);
        if (!level.isClientSide && entity instanceof Player player) {
            player.addEffect(new MobEffectInstance(MobEffects.REGENERATION, 200, 1));  // Regen II 10s
            player.addEffect(new MobEffectInstance(MobEffects.DAMAGE_BOOST, 600, 0));  // Strength I 30s
            player.addEffect(new MobEffectInstance(MobEffects.ABSORPTION, 1200, 0));   // Absorption I 60s
        }
        return result;
    }

    @Override
    public UseAnim getUseAnimation(ItemStack stack) {
        return UseAnim.DRINK;
    }
}
