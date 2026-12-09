package me.falix.rubimod.item.tools;

import me.falix.rubimod.item.charge.RubyCharge;
import me.falix.rubimod.item.charge.RubyChargeable;
import me.falix.rubimod.item.charge.RubyToolCharging;
import me.falix.rubimod.sound.ModSounds;
import net.minecraft.network.chat.Component;
import net.minecraft.server.level.ServerPlayer;
import net.minecraft.sounds.SoundSource;
import net.minecraft.world.InteractionHand;
import net.minecraft.world.InteractionResultHolder;
import net.minecraft.world.effect.MobEffectInstance;
import net.minecraft.world.effect.MobEffects;
import net.minecraft.world.entity.LivingEntity;
import net.minecraft.world.entity.player.Player;
import net.minecraft.world.item.ItemStack;
import net.minecraft.world.item.SwordItem;
import net.minecraft.world.item.Tier;
import net.minecraft.world.item.TooltipFlag;
import net.minecraft.world.level.Level;

import java.util.List;

/**
 * Charged ability (right-click): resonance pulse. Every creature within
 * range that is physically moving (walking or swimming; not standing still
 * or flying) glows through walls for a few seconds.
 */
public class RubySwordItem extends SwordItem implements RubyChargeable {

    // ---- Tuning (proposed values; adjust freely) ----
    public static final int PULSE_COST = 150;
    public static final double PULSE_RADIUS = 48.0;
    public static final int GLOW_TICKS = 100;
    public static final int PULSE_COOLDOWN_TICKS = 60;
    /** Squared horizontal speed (blocks/tick) above which a mob counts as moving. */
    private static final double MOVING_THRESHOLD_SQR = 1.0E-5;

    public RubySwordItem(Tier tier, Properties properties) {
        super(tier, properties);
    }

    @Override
    public InteractionResultHolder<ItemStack> use(Level level, Player player, InteractionHand hand) {
        ItemStack stack = player.getItemInHand(hand);
        if (RubyCharge.get(stack, level) < PULSE_COST) {
            if (player instanceof ServerPlayer serverPlayer) {
                RubyAbilities.notEnoughCharge(serverPlayer, PULSE_COST);
            }
            return InteractionResultHolder.fail(stack);
        }
        if (player instanceof ServerPlayer serverPlayer) {
            RubyCharge.trySpend(stack, level, PULSE_COST);
            pulse(serverPlayer);
            player.getCooldowns().addCooldown(this, PULSE_COOLDOWN_TICKS);
        }
        return InteractionResultHolder.sidedSuccess(stack, level.isClientSide());
    }

    private static void pulse(ServerPlayer player) {
        List<LivingEntity> moving = player.level().getEntitiesOfClass(LivingEntity.class,
                player.getBoundingBox().inflate(PULSE_RADIUS),
                e -> e != player && e.isAlive() && !e.isSpectator()
                        && e.distanceToSqr(player) <= PULSE_RADIUS * PULSE_RADIUS
                        && isMoving(e));
        for (LivingEntity entity : moving) {
            entity.addEffect(new MobEffectInstance(MobEffects.GLOWING, GLOW_TICKS, 0, false, false), player);
        }
        player.level().playSound(null, player.getX(), player.getY(), player.getZ(),
                ModSounds.RESONANCE_SENSOR_RESONATE, SoundSource.PLAYERS, 1.0f, 0.6f);
        player.displayClientMessage(Component.translatable("message.rubi-mod.pulse", moving.size()), true);
    }

    private static boolean isMoving(LivingEntity entity) {
        if (entity instanceof ServerPlayer other) {
            return RubyToolCharging.recentlyMoved(other);
        }
        boolean grounded = entity.onGround() || entity.isInWater();
        return grounded && entity.getDeltaMovement().horizontalDistanceSqr() > MOVING_THRESHOLD_SQR;
    }

    @Override
    public void appendHoverText(ItemStack stack, TooltipContext context, List<Component> tooltip, TooltipFlag flag) {
        super.appendHoverText(stack, context, tooltip, flag);
        RubyCharge.appendTooltip(stack, tooltip);
    }
}
